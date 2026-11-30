package dice

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-zeromq/zmq4"
)

func TestRequestValidate(t *testing.T) {
	good := []Request{{1, 1, 20, 0}, {6, 4, 6, 1}, {3, 2, 100, 1}}
	for _, r := range good {
		if err := r.Validate(); err != nil {
			t.Errorf("%v: unexpected error %v", r, err)
		}
	}
	bad := []Request{{0, 1, 6, 0}, {1, 0, 6, 0}, {1, 1, 7, 0}, {1, 4, 6, 4}, {1, 4, 6, -1}}
	for _, r := range bad {
		if err := r.Validate(); err == nil {
			t.Errorf("%v: expected an error", r)
		}
	}
	if got := (Request{6, 4, 6, 1}).String(); got != "6,4,6,1" {
		t.Errorf("wire format = %q", got)
	}
}

func TestLocalRoll(t *testing.T) {
	for range 500 {
		res, err := Local{}.Roll(Request{6, 4, 6, 1})
		if err != nil || res.Source != SourceLocal || len(res.Totals) != 6 {
			t.Fatalf("Roll = %+v, %v", res, err)
		}
		for _, v := range res.Totals {
			if v < 3 || v > 18 {
				t.Fatalf("4d6 drop lowest gave %d", v)
			}
		}
	}
	if _, err := (Local{}).Roll(Request{1, 1, 7, 0}); err == nil {
		t.Fatal("expected an error for a d7")
	}
}

func TestParseReply(t *testing.T) {
	if got, err := parseReply("12, 15,9", 3); err != nil || !slices.Equal(got, []int{12, 15, 9}) {
		t.Errorf("parseReply = %v, %v", got, err)
	}
	if _, err := parseReply("error: sides must be one of ...", 1); !errors.Is(err, ErrServiceReply) {
		t.Errorf("service error not recognised: %v", err)
	}
	for _, bad := range []string{"1,2", "x", ""} {
		if _, err := parseReply(bad, 3); err == nil {
			t.Errorf("parseReply(%q) should fail", bad)
		}
	}
}

// fakeService runs a REP socket that answers like dice-roller-micro, or
// never answers when silent is true. It returns the address to dial.
func fakeService(t *testing.T, silent bool) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	rep := zmq4.NewRep(ctx)
	if err := rep.Listen("tcp://127.0.0.1:0"); err != nil {
		t.Fatalf("listen: %v", err)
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
			reply := answer(string(msg.Bytes()))
			if err := rep.Send(zmq4.NewMsgString(reply)); err != nil {
				return
			}
		}
	}()
	return "tcp://" + rep.Addr().String()
}

// answer mimics the service: a total of 3 for every batch, or an error.
func answer(s string) string {
	v, err := parseReply(s, 4) // the request has the same shape as a 4-total reply
	if err != nil {
		return "error: expected 4 integers"
	}
	r := Request{Batch: v[0], Count: v[1], Sides: v[2], Drop: v[3]}
	if err := r.Validate(); err != nil {
		return "error: " + err.Error()
	}
	return strings.TrimSuffix(strings.Repeat("3,", r.Batch), ",")
}

func TestRemoteRoll(t *testing.T) {
	rm := Remote{Addr: fakeService(t, false), Timeout: 2 * time.Second}

	res, err := rm.Roll(Request{6, 4, 6, 1})
	if err != nil {
		t.Fatalf("Roll: %v", err)
	}
	if res.Source != SourceService || !slices.Equal(res.Totals, []int{3, 3, 3, 3, 3, 3}) {
		t.Fatalf("Roll = %+v", res)
	}

	// Several rolls in a row each use a fresh socket.
	for range 5 {
		if _, err := rm.Roll(Request{1, 1, 20, 0}); err != nil {
			t.Fatalf("repeat roll: %v", err)
		}
	}
}

func TestRemoteServiceDown(t *testing.T) {
	rm := Remote{Addr: "tcp://127.0.0.1:1", Timeout: 500 * time.Millisecond}
	start := time.Now()
	if _, err := rm.Roll(Request{1, 1, 20, 0}); err == nil {
		t.Fatal("expected an error with no service running")
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("took %v to fail", d)
	}
}

func TestRemoteTimeout(t *testing.T) {
	rm := Remote{Addr: fakeService(t, true), Timeout: 200 * time.Millisecond}
	start := time.Now()
	_, err := rm.Roll(Request{1, 1, 20, 0})
	if err == nil || !strings.Contains(err.Error(), "no reply") {
		t.Fatalf("expected a timeout, got %v", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("timeout took %v", d)
	}
}

type fakeRoller struct {
	calls int
	err   error
	res   Result
}

func (f *fakeRoller) Roll(Request) (Result, error) {
	f.calls++
	return f.res, f.err
}

func TestFallback(t *testing.T) {
	primary := &fakeRoller{res: Result{Totals: []int{20}, Source: SourceService}}
	backup := &fakeRoller{res: Result{Totals: []int{1}, Source: SourceLocal}}
	now := time.Unix(0, 0)
	f := &Fallback{Primary: primary, Backup: backup, Cooldown: 10 * time.Second, now: func() time.Time { return now }}
	req := Request{1, 1, 20, 0}

	if res, _ := f.Roll(req); res.Source != SourceService {
		t.Fatalf("healthy service not used: %+v", res)
	}

	primary.err = errors.New("down")
	if res, _ := f.Roll(req); res.Source != SourceLocal {
		t.Fatalf("no fallback on failure: %+v", res)
	}

	// During the cooldown the service isn't tried at all.
	calls := primary.calls
	now = now.Add(5 * time.Second)
	f.Roll(req)
	if primary.calls != calls {
		t.Fatal("service was retried during the cooldown")
	}

	// After the cooldown it is tried again, and used once it's back.
	primary.err = nil
	now = now.Add(6 * time.Second)
	if res, _ := f.Roll(req); res.Source != SourceService {
		t.Fatalf("service not used after recovering: %+v", res)
	}

	// Bad requests fail without touching either roller.
	calls, bcalls := primary.calls, backup.calls
	if _, err := f.Roll(Request{1, 1, 7, 0}); err == nil {
		t.Fatal("expected a validation error")
	}
	if primary.calls != calls || backup.calls != bcalls {
		t.Fatal("invalid request reached a roller")
	}
}

// TestLiveService talks to a running dice-roller-micro. It is skipped unless
// DNDWIZ_LIVE_DICE is set, e.g. DNDWIZ_LIVE_DICE=1 go test ./dice -run Live
func TestLiveService(t *testing.T) {
	if os.Getenv("DNDWIZ_LIVE_DICE") == "" {
		t.Skip("set DNDWIZ_LIVE_DICE=1 with dice-roller-micro running")
	}
	addr := os.Getenv("DNDWIZ_DICE_ADDR")
	if addr == "" {
		addr = DefaultAddr
	}
	rm := Remote{Addr: addr, Timeout: 2 * time.Second}

	res, err := rm.Roll(Request{6, 4, 6, 1})
	if err != nil {
		t.Fatalf("Roll: %v", err)
	}
	t.Logf("6x 4d6 drop lowest: %v", res.Totals)
	for _, v := range res.Totals {
		if v < 3 || v > 18 {
			t.Fatalf("bad score %d", v)
		}
	}
	// The app's default roller should use the service, not the backup.
	if res, err := NewDefault(addr).Roll(Request{1, 1, 20, 0}); err != nil || res.Source != SourceService {
		t.Fatalf("default roller = %+v, %v; want the dice service", res, err)
	}
	for range 20 {
		res, err := rm.Roll(Request{1, 1, 6, 0})
		if err != nil || res.Totals[0] < 1 || res.Totals[0] > 6 {
			t.Fatalf("d6 = %v, %v", res, err)
		}
	}
}
