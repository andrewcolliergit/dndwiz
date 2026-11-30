// Package pdfexport asks the pdf-out service to turn Markdown into a PDF.
package pdfexport

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"dndwiz/internal/zmqreq"
)

// DefaultAddr is where dndwiz expects pdf-out. pdf-out's own default is port
// 5555, which the dice roller uses, so start it with --bind 'tcp://*:5556'.
const DefaultAddr = "tcp://127.0.0.1:5556"

// ErrUnavailable means the service couldn't be reached or didn't answer.
var ErrUnavailable = errors.New("PDF service is not available")

// Exporter talks to pdf-out.
type Exporter struct {
	Addr    string
	Timeout time.Duration
}

// New returns an Exporter for addr, or DefaultAddr when addr is empty.
func New(addr string) Exporter {
	if addr == "" {
		addr = DefaultAddr
	}
	return Exporter{Addr: addr, Timeout: 30 * time.Second}
}

type request struct {
	Markdown string `json:"markdown"`
	Filename string `json:"filename"`
	Title    string `json:"title,omitempty"`
}

type reply struct {
	Status string `json:"status"`
	Path   string `json:"path"`
	Error  string `json:"error"`
}

// Export asks the service to write markdown as a PDF at path, which should be
// absolute: the service saves relative paths under its own output folder. It
// returns the path the service wrote.
func (e Exporter) Export(markdown, path, title string) (string, error) {
	payload, err := json.Marshal(request{Markdown: markdown, Filename: path, Title: title})
	if err != nil {
		return "", err
	}

	raw, err := zmqreq.Do(e.Addr, string(payload), e.Timeout)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnavailable, err)
	}

	var r reply
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return "", fmt.Errorf("PDF service sent an unreadable reply: %q", raw)
	}
	switch {
	case r.Status == "ok" && r.Path != "":
		return r.Path, nil
	case r.Status == "error" && r.Error != "":
		return "", fmt.Errorf("PDF service: %s", r.Error)
	}
	return "", fmt.Errorf("PDF service sent an unexpected reply: %q", raw)
}

// OutputPath is where a character's PDF goes: dir/<name>_<stamp>.pdf, or
// dir/<name>.pdf when stamp is empty. An empty dir means the current folder.
// The result is absolute.
func OutputPath(dir, name, stamp string) (string, error) {
	if dir == "" {
		dir = "."
	}
	if strings.HasPrefix(dir, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	file := strings.TrimSuffix(FileName(name), ".pdf")
	if s := safeName(stamp); s != "" {
		file += "_" + s
	}
	return filepath.Join(abs, file+".pdf"), nil
}

// FileName turns a character name into a safe file name, e.g.
// "Vex the Bold!" -> "Vex_the_Bold.pdf".
func FileName(name string) string {
	if s := safeName(name); s != "" {
		return s + ".pdf"
	}
	return "character.pdf"
}

// safeName keeps letters, digits, '-' and '_', joining words with '_'.
// It returns "" when nothing is left.
func safeName(s string) string {
	var b strings.Builder
	for _, word := range strings.Fields(s) {
		var w strings.Builder
		for _, r := range word {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
				w.WriteRune(r)
			}
		}
		if w.Len() == 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('_')
		}
		b.WriteString(w.String())
	}
	return b.String()
}
