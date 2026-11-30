// Package timestamp gets the current date and time as text from the
// timestamp-micro service, falling back to the local clock when the service
// isn't available. Both give the same text for the same moment.
package timestamp

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"dndwiz/internal/zmqreq"
)

// DefaultAddr is where timestamp-micro listens.
const DefaultAddr = "tcp://127.0.0.1:5560"

// Formats dndwiz uses. The service has more; see its README.
const (
	DateText       = "date_text"       // "November 30, 2026"
	DateUnderscore = "date_underscore" // "11_30_2026", safe in file names
)

// layouts are Go's equivalents of the service's strftime formats, so the
// local fallback produces the same text.
var layouts = map[string]string{
	"date_num":          "01/02/2006",
	"date_text":         "January 02, 2006",
	"date_condensed":    "01022006",
	"date_underscore":   "01_02_2006",
	"month_day_num":     "01/02",
	"month_day_text":    "January 02",
	"month_num":         "01",
	"month_text":        "January",
	"day":               "02",
	"weekday":           "Monday",
	"year":              "2006",
	"12h_time":          "03:04 PM",
	"24h_time":          "15:04",
	"24h_datetime_num":  "01/02/2006 15:04",
	"24h_datetime_text": "January 02, 2006 at 15:04",
	"12h_datetime_num":  "01/02/2006 03:04 PM",
	"12h_datetime_text": "January 02, 2006 at 03:04 PM",
}

// Source says where a timestamp came from.
type Source int

const (
	SourceLocal Source = iota
	SourceService
)

func (s Source) String() string {
	if s == SourceService {
		return "timestamp service"
	}
	return "local clock"
}

// Stamper returns the current time in a named format. It never fails for a
// known format, because it falls back to the local clock.
type Stamper interface {
	Stamp(format string) (string, Source, error)
}

// Local formats the computer's clock.
type Local struct {
	Now func() time.Time // nil means time.Now
}

func (l Local) Stamp(format string) (string, Source, error) {
	layout, ok := layouts[format]
	if !ok {
		return "", SourceLocal, fmt.Errorf("unknown timestamp format %q", format)
	}
	now := time.Now
	if l.Now != nil {
		now = l.Now
	}
	return now().Format(layout), SourceLocal, nil
}

// Remote asks timestamp-micro.
type Remote struct {
	Addr    string
	Timeout time.Duration
}

func (r Remote) Stamp(format string) (string, Source, error) {
	if _, ok := layouts[format]; !ok {
		return "", SourceService, fmt.Errorf("unknown timestamp format %q", format)
	}
	reply, err := zmqreq.Do(r.Addr, format, r.Timeout)
	if err != nil {
		return "", SourceService, fmt.Errorf("timestamp service at %w", err)
	}
	if strings.HasPrefix(reply, "ERROR:") || reply == "" {
		return "", SourceService, fmt.Errorf("timestamp service: %s", reply)
	}
	return reply, SourceService, nil
}

// Fallback tries the service and uses the local clock when it fails. After a
// failure it skips the service for Cooldown, so a missing service doesn't add
// a delay every time.
type Fallback struct {
	Primary  Stamper
	Backup   Stamper
	Cooldown time.Duration

	mu        sync.Mutex
	downUntil time.Time
	now       func() time.Time // for tests
}

func (f *Fallback) clock() time.Time {
	if f.now != nil {
		return f.now()
	}
	return time.Now()
}

func (f *Fallback) Stamp(format string) (string, Source, error) {
	if _, ok := layouts[format]; !ok {
		return "", SourceLocal, fmt.Errorf("unknown timestamp format %q", format)
	}
	f.mu.Lock()
	skip := f.clock().Before(f.downUntil)
	f.mu.Unlock()

	if !skip {
		if s, src, err := f.Primary.Stamp(format); err == nil {
			return s, src, nil
		}
		f.mu.Lock()
		f.downUntil = f.clock().Add(f.Cooldown)
		f.mu.Unlock()
	}
	return f.Backup.Stamp(format)
}

// New returns the app's stamper: the service at addr (DefaultAddr when
// empty), with the local clock as the backup.
func New(addr string) Stamper {
	if addr == "" {
		addr = DefaultAddr
	}
	return &Fallback{
		Primary:  Remote{Addr: addr, Timeout: 500 * time.Millisecond},
		Backup:   Local{},
		Cooldown: 10 * time.Second,
	}
}
