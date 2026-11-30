package dndapi

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"dndwiz/character/species"
)

func TestCachedNeverFetches(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	c := l.Cached()

	if _, err := c.SpeciesTraits(species.Halfling); !errors.Is(err, ErrNotLoaded) {
		t.Fatalf("err = %v, want ErrNotLoaded", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("cache-only lookup made requests: %v", f.calls)
	}
	if !l.Pending() {
		t.Fatal("the missed record was not queued")
	}
}

// drain runs FetchNext until nothing is left, failing on errors.
func drain(t *testing.T, l *Library) int {
	t.Helper()
	steps := 0
	for {
		more, err := l.FetchNext()
		if err != nil {
			t.Fatalf("FetchNext: %v", err)
		}
		steps++
		if !more {
			return steps
		}
		if steps > 1000 {
			t.Fatal("FetchNext never finished")
		}
	}
}

func TestWantedRecordsFillInStepByStep(t *testing.T) {
	l := NewLibrary(newFake(fixtures))
	c := l.Cached()

	// Each render asks for the next missing record until all are cached,
	// the way a screen redraws after every background step.
	for range 10 {
		if traits, err := c.SpeciesTraits(species.Halfling); err == nil {
			if len(traits) != 2 {
				t.Fatalf("traits = %+v", traits)
			}
			return
		}
		if _, err := l.FetchNext(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("traits never loaded")
}

func TestWantedJumpsTheQueue(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	l.QueueAll()

	l.Cached().Feat(1) // feat.Alert: not in the fixtures, but asked for
	l.Cached().Trait("luck")
	l.FetchNext()
	l.FetchNext()

	if f.count("feats/alert") != 1 || f.count("traits/luck") != 1 {
		t.Fatalf("wanted records not fetched first: %v", f.calls)
	}
}

func TestQueueAllDrains(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	l.QueueAll()
	if !l.Pending() {
		t.Fatal("nothing queued")
	}
	drain(t, l) // most records 404 in the fixtures; those jobs are dropped
	if l.Pending() {
		t.Fatal("still pending after draining")
	}
	// What the fixtures do have is now cached.
	if _, err := l.Cached().SpeciesTraits(species.Halfling); err != nil {
		t.Fatalf("Halfling traits not cached: %v", err)
	}
}

func TestMissingRecordIsNotRequested(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	l.Cached().Trait("no-such-trait")
	drain(t, l)
	// A screen redrawing asks again, but the 404 is remembered.
	if _, err := l.Cached().Trait("no-such-trait"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if l.Pending() || f.count("traits/no-such-trait") != 1 {
		t.Fatalf("pending=%v requests=%d", l.Pending(), f.count("traits/no-such-trait"))
	}
}

func TestUnavailableKeepsWorkQueued(t *testing.T) {
	f := newFake(fixtures)
	f.err = fmt.Errorf("%w: refused", ErrUnavailable)
	now := time.Unix(0, 0)
	l := NewLibrary(f)
	l.st.now = func() time.Time { return now }
	l.Cached().Trait("luck")

	more, err := l.FetchNext()
	if !errors.Is(err, ErrUnavailable) || !more {
		t.Fatalf("FetchNext = %v, %v", more, err)
	}
	// During the cooldown FetchNext doesn't touch the service.
	l.FetchNext()
	if f.count("traits/luck") != 1 {
		t.Fatalf("requests during cooldown: %v", f.calls)
	}
	// Once the service is back, the queued record arrives.
	f.err = nil
	now = now.Add(time.Minute)
	drain(t, l)
	if tr, err := l.Cached().Trait("luck"); err != nil || tr.Name != "Luck" {
		t.Fatalf("Trait = %+v, %v", tr, err)
	}
}
