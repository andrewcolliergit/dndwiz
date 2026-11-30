package timestamp

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-zeromq/zmq4"
)

var moment = time.Date(2026, 6, 21, 4, 24, 0, 0, time.Local)

func fixed() time.Time { return moment }

// TestLocalMatchesServiceFormats checks every layout against the examples
// timestamp-micro's strftime formats produce for the same moment.
func TestLocalMatchesServiceFormats(t *testing.T) {
	want := map[string]string{
		"date_num":          "06/21/2026",
		"date_text":         "June 21, 2026",
		"date_condensed":    "06212026",
		"date_underscore":   "06_21_2026",
		"month_day_num":     "06/21",
		"month_day_text":    "June 21",
		"month_num":         "06",
		"month_text":        "June",
		"day":               "21",
		"weekday":           "Sunday",
		"year":              "2026",
		"12h_time":          "04:24 AM",
		"24h_time":          "04:24",
		"24h_datetime_num":  "06/21/2026 04:24",
		"24h_datetime_text": "June 21, 2026 at 04:24",
		"12h_datetime_num":  "06/21/2026 04:24 AM",
		"12h_datetime_text": "June 21, 2026 at 04:24 AM",
	}
	if len(want) != len(layouts) {
		t.Fatalf("%d layouts, %d expected", len(layouts), len(want))
	}
	l := Local{Now: fixed}
	for format, w := range want {
		got, src, err := l.Stamp(format)
		if err != nil || got != w || src != SourceLocal {
			t.Errorf("%s = %q, %v, %v; want %q", format, got, src, err, w)
		}
	}
	if _, _, err := l.Stamp("nope"); err == nil {
		t.Error("unknown format should fail")
	}
}

// fakeService answers like timestamp-micro, or never answers when silent.
func fakeService(t *testing.T, silent bool) string {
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
			if silent {
				continue
			}
			reply := "ERROR: Command '" + string(msg.Bytes()) + "' not recognized."
			if s, _, err := (Local{Now: fixed}).Stamp(string(msg.Bytes())); err == nil {
				reply = s
			}
			if rep.Send(zmq4.NewMsgString(reply)) != nil {
				return
			}
		}
	}()
	return "tcp://" + rep.Addr().String()
}

func TestRemote(t *testing.T) {
	r := Remote{Addr: fakeService(t, false), Timeout: 2 * time.Second}
	got, src, err := r.Stamp(DateText)
	if err != nil || got != "June 21, 2026" || src != SourceService {
		t.Fatalf("Stamp = %q, %v, %v", got, src, err)
	}
}

func TestRemoteDownAndSilent(t *testing.T) {
	if _, _, err := (Remote{Addr: "tcp://127.0.0.1:1", Timeout: time.Second}).Stamp(DateText); err == nil {
		t.Error("expected an error with no service")
	}
	start := time.Now()
	if _, _, err := (Remote{Addr: fakeService(t, true), Timeout: 200 * time.Millisecond}).Stamp(DateText); err == nil {
		t.Error("expected a timeout")
	}
	if time.Since(start) > time.Second {
		t.Error("timeout took too long")
	}
}

type fakeStamper struct {
	calls int
	err   error
	src   Source
}

func (f *fakeStamper) Stamp(string) (string, Source, error) {
	f.calls++
	return "x", f.src, f.err
}

func TestFallback(t *testing.T) {
	primary := &fakeStamper{src: SourceService}
	now := time.Unix(0, 0)
	f := &Fallback{Primary: primary, Backup: Local{Now: fixed}, Cooldown: 10 * time.Second, now: func() time.Time { return now }}

	if _, src, _ := f.Stamp(DateText); src != SourceService {
		t.Fatal("healthy service not used")
	}
	primary.err = errors.New("down")
	if s, src, err := f.Stamp(DateText); err != nil || src != SourceLocal || s != "June 21, 2026" {
		t.Fatalf("fallback = %q, %v, %v", s, src, err)
	}
	calls := primary.calls
	now = now.Add(5 * time.Second)
	f.Stamp(DateText)
	if primary.calls != calls {
		t.Error("service retried during the cooldown")
	}
	primary.err = nil
	now = now.Add(10 * time.Second)
	if _, src, _ := f.Stamp(DateText); src != SourceService {
		t.Error("service not used after recovering")
	}
	if _, _, err := f.Stamp("nope"); err == nil || primary.calls > calls+2 {
		t.Error("unknown format should fail without asking the service")
	}
}

// TestLiveService talks to a running timestamp-micro. Skipped unless
// DNDWIZ_LIVE_TIME is set:
//
//	DNDWIZ_LIVE_TIME=1 go test ./timestamp -run Live -v
func TestLiveService(t *testing.T) {
	if os.Getenv("DNDWIZ_LIVE_TIME") == "" {
		t.Skip("set DNDWIZ_LIVE_TIME=1 with timestamp-micro running on " + DefaultAddr)
	}
	addr := os.Getenv("DNDWIZ_TIME_ADDR")
	if addr == "" {
		addr = DefaultAddr
	}
	r := Remote{Addr: addr, Timeout: 2 * time.Second}
	// Every format the client knows must be one the service knows, and the
	// service's text must match the local fallback's (taken just after, so
	// allow a minute boundary in between).
	for format := range layouts {
		got, _, err := r.Stamp(format)
		if err != nil {
			t.Errorf("%s: %v", format, err)
			continue
		}
		local, _, _ := Local{}.Stamp(format)
		if got != local && !strings.Contains(format, "time") {
			t.Errorf("%s: service %q, local %q", format, got, local)
		}
		if strings.Contains(format, "time") && !regexp.MustCompile(`\d\d:\d\d`).MatchString(got) {
			t.Errorf("%s: %q has no time", format, got)
		}
	}
	got, _, _ := New(addr).Stamp(DateText)
	t.Logf("date_text from the service: %s", got)
}
