package pdfexport

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-zeromq/zmq4"
)

func TestFileName(t *testing.T) {
	cases := map[string]string{
		"Vex":              "Vex.pdf",
		"Vex the Bold!":    "Vex_the_Bold.pdf",
		"  Ana-Lyn  O_Ma ": "Ana-Lyn_O_Ma.pdf",
		"../../etc/passwd": "etcpasswd.pdf",
		"Zoë Þórr":         "Zoë_Þórr.pdf",
		"":                 "character.pdf",
		"!!! ???":          "character.pdf",
	}
	for in, want := range cases {
		if got := FileName(in); got != want {
			t.Errorf("FileName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOutputPath(t *testing.T) {
	wd, _ := os.Getwd()
	if got, _ := OutputPath("", "Vex", ""); got != filepath.Join(wd, "Vex.pdf") {
		t.Errorf("default dir: %q", got)
	}
	home, _ := os.UserHomeDir()
	if got, _ := OutputPath("~/sheets", "Vex", ""); got != filepath.Join(home, "sheets", "Vex.pdf") {
		t.Errorf("home dir: %q", got)
	}
	if got, _ := OutputPath("/tmp/x", "Vex", ""); got != "/tmp/x/Vex.pdf" {
		t.Errorf("absolute dir: %q", got)
	}
	if got, _ := OutputPath("/tmp/x", "Vex the Bold", "11_30_2026"); got != "/tmp/x/Vex_the_Bold_11_30_2026.pdf" {
		t.Errorf("with a date: %q", got)
	}
	if got, _ := OutputPath("/tmp/x", "", "11/30/2026"); got != "/tmp/x/character_11302026.pdf" {
		t.Errorf("unsafe date characters are dropped: %q", got)
	}
}

// fakeService answers each request with reply(request).
func fakeService(t *testing.T, reply func(request) string) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	rep := zmq4.NewRep(ctx)
	if err := rep.Listen("tcp://127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); rep.Close() })
	go func() {
		for {
			msg, err := rep.Recv()
			if err != nil {
				return
			}
			var r request
			json.Unmarshal(msg.Bytes(), &r)
			if rep.Send(zmq4.NewMsgString(reply(r))) != nil {
				return
			}
		}
	}()
	return "tcp://" + rep.Addr().String()
}

func TestExportOK(t *testing.T) {
	var got request
	addr := fakeService(t, func(r request) string {
		got = r
		return `{"status": "ok", "path": "/abs/Vex.pdf"}`
	})
	e := Exporter{Addr: addr, Timeout: 2 * time.Second}

	md := "# Vex\n\nQuotes \" and \\ backslashes\n"
	path, err := e.Export(md, "/abs/Vex.pdf", "Vex - Character Sheet")
	if err != nil || path != "/abs/Vex.pdf" {
		t.Fatalf("Export = %q, %v", path, err)
	}
	if got.Markdown != md || got.Filename != "/abs/Vex.pdf" || got.Title != "Vex - Character Sheet" {
		t.Fatalf("service received %+v", got)
	}
}

func TestExportServiceError(t *testing.T) {
	addr := fakeService(t, func(request) string {
		return `{"status": "error", "error": "permission denied"}`
	})
	_, err := Exporter{Addr: addr, Timeout: 2 * time.Second}.Export("# x", "/abs/x.pdf", "")
	if err == nil || !strings.Contains(err.Error(), "permission denied") || errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestExportBadReply(t *testing.T) {
	for _, bad := range []string{"not json", `{"status": "ok"}`, `{"status": "maybe"}`} {
		addr := fakeService(t, func(request) string { return bad })
		if _, err := (Exporter{Addr: addr, Timeout: 2 * time.Second}).Export("# x", "/x.pdf", ""); err == nil {
			t.Errorf("reply %q should fail", bad)
		}
	}
}

func TestExportServiceDown(t *testing.T) {
	_, err := Exporter{Addr: "tcp://127.0.0.1:1", Timeout: time.Second}.Export("# x", "/x.pdf", "")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

// TestLiveService exports a real PDF through a running pdf-out. It is skipped
// unless DNDWIZ_LIVE_PDF is set:
//
//	DNDWIZ_LIVE_PDF=1 go test ./pdfexport -run Live
func TestLiveService(t *testing.T) {
	if os.Getenv("DNDWIZ_LIVE_PDF") == "" {
		t.Skip("set DNDWIZ_LIVE_PDF=1 with pdf-out running on " + DefaultAddr)
	}
	e := New(os.Getenv("DNDWIZ_PDF_ADDR"))
	path := filepath.Join(t.TempDir(), "Live_Test.pdf")

	written, err := e.Export("# Live Test\n\n| a | b |\n|---|---|\n| 1 | 2 |\n", path, "Live Test")
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	data, err := os.ReadFile(written)
	if err != nil {
		t.Fatalf("reading %s: %v", written, err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("%s is not a PDF", written)
	}
	t.Logf("wrote %s (%d bytes)", written, len(data))
}
