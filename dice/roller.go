package dice

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-zeromq/zmq4"
)

// Request asks for Batch separate rolls of Count dice with Sides faces each,
// dropping the lowest Drop dice from every roll. It mirrors the dice service's
// "batch,count,sides,drop" wire format.
type Request struct {
	Batch, Count, Sides, Drop int
}

// ValidSides lists the dice the service accepts.
var ValidSides = []int{4, 6, 8, 10, 12, 20, 100}

// Validate applies the same rules as the dice service.
func (r Request) Validate() error {
	switch {
	case r.Batch < 1:
		return fmt.Errorf("batch must be at least 1, got %d", r.Batch)
	case r.Count < 1:
		return fmt.Errorf("count must be at least 1, got %d", r.Count)
	case !slices.Contains(ValidSides, r.Sides):
		return fmt.Errorf("sides must be one of %v, got %d", ValidSides, r.Sides)
	case r.Drop < 0 || r.Drop >= r.Count:
		return fmt.Errorf("drop must be between 0 and %d, got %d", r.Count-1, r.Drop)
	}
	return nil
}

func (r Request) String() string {
	return fmt.Sprintf("%d,%d,%d,%d", r.Batch, r.Count, r.Sides, r.Drop)
}

// Source says which roller produced a result.
type Source int

const (
	SourceLocal Source = iota
	SourceService
)

func (s Source) String() string {
	if s == SourceService {
		return "dice service"
	}
	return "local dice"
}

// Result holds one total per batch and where the roll came from.
type Result struct {
	Totals []int
	Source Source
}

// Roller rolls dice. Implementations must be safe for concurrent use.
type Roller interface {
	Roll(Request) (Result, error)
}

// --- Local ---

// Local rolls in-process. It is the backup when the service is unavailable.
type Local struct{}

func (Local) Roll(r Request) (Result, error) {
	if err := r.Validate(); err != nil {
		return Result{}, err
	}
	totals := make([]int, r.Batch)
	rolls := make([]int, r.Count)
	for b := range totals {
		for i := range rolls {
			rolls[i] = Roll(r.Sides)
		}
		slices.Sort(rolls)
		for _, v := range rolls[r.Drop:] {
			totals[b] += v
		}
	}
	return Result{Totals: totals, Source: SourceLocal}, nil
}

// --- Remote ---

// DefaultAddr is where dice-roller-micro listens by default.
const DefaultAddr = "tcp://127.0.0.1:5555"

// Remote asks the dice-roller-micro service over ZeroMQ.
//
// Each roll opens its own REQ socket. A REQ socket that misses a reply is
// stuck, so a fresh socket per request is the simplest way to recover from
// timeouts. The service is local, so the extra connection is cheap.
type Remote struct {
	Addr    string
	Timeout time.Duration
}

// ErrServiceReply is wrapped around "error: ..." replies from the service.
var ErrServiceReply = errors.New("dice service rejected the request")

func (rm Remote) Roll(r Request) (Result, error) {
	if err := r.Validate(); err != nil {
		return Result{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), rm.Timeout)
	defer cancel()

	sock := zmq4.NewReq(ctx, zmq4.WithDialerMaxRetries(0), zmq4.WithDialerTimeout(rm.Timeout))
	defer sock.Close()

	reply := make(chan string, 1)
	failed := make(chan error, 1)
	go func() {
		if err := sock.Dial(rm.Addr); err != nil {
			failed <- err
			return
		}
		if err := sock.Send(zmq4.NewMsgString(r.String())); err != nil {
			failed <- err
			return
		}
		msg, err := sock.Recv()
		if err != nil {
			failed <- err
			return
		}
		reply <- string(msg.Bytes())
	}()

	select {
	case s := <-reply:
		totals, err := parseReply(s, r.Batch)
		if err != nil {
			return Result{}, err
		}
		return Result{Totals: totals, Source: SourceService}, nil
	case err := <-failed:
		return Result{}, fmt.Errorf("dice service at %s: %w", rm.Addr, err)
	case <-ctx.Done():
		return Result{}, fmt.Errorf("dice service at %s: no reply within %v", rm.Addr, rm.Timeout)
	}
}

func parseReply(s string, batch int) ([]int, error) {
	if msg, ok := strings.CutPrefix(s, "error:"); ok {
		return nil, fmt.Errorf("%w: %s", ErrServiceReply, strings.TrimSpace(msg))
	}
	parts := strings.Split(s, ",")
	if len(parts) != batch {
		return nil, fmt.Errorf("dice service sent %d totals, want %d: %q", len(parts), batch, s)
	}
	totals := make([]int, batch)
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("dice service sent a bad total %q", p)
		}
		totals[i] = n
	}
	return totals, nil
}

// --- Fallback ---

// Fallback tries Primary and uses Backup when it fails. After a failure it
// skips Primary for Cooldown, so an unreachable service doesn't add a delay to
// every roll.
type Fallback struct {
	Primary, Backup Roller
	Cooldown        time.Duration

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

func (f *Fallback) Roll(r Request) (Result, error) {
	if err := r.Validate(); err != nil {
		return Result{}, err // a bad request fails the same way everywhere
	}

	f.mu.Lock()
	skip := f.clock().Before(f.downUntil)
	f.mu.Unlock()

	if !skip {
		res, err := f.Primary.Roll(r)
		if err == nil {
			return res, nil
		}
		f.mu.Lock()
		f.downUntil = f.clock().Add(f.Cooldown)
		f.mu.Unlock()
	}
	return f.Backup.Roll(r)
}

// NewDefault returns the app's roller: the service at addr, falling back to
// local dice.
func NewDefault(addr string) Roller {
	if addr == "" {
		addr = DefaultAddr
	}
	return &Fallback{
		Primary:  Remote{Addr: addr, Timeout: 500 * time.Millisecond},
		Backup:   Local{},
		Cooldown: 10 * time.Second,
	}
}
