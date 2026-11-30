package dndapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dndwiz/character/class"
	"dndwiz/character/feat"
	"dndwiz/character/species"
)

// fakeGetter serves canned records keyed by Query.String().
type fakeGetter struct {
	mu      sync.Mutex
	records map[string]string
	err     error // returned for every query when set
	calls   map[string]int
	delay   time.Duration
}

func newFake(records map[string]string) *fakeGetter {
	return &fakeGetter{records: records, calls: map[string]int{}}
}

func (f *fakeGetter) Get(q Query) (json.RawMessage, error) {
	time.Sleep(f.delay)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[q.String()]++
	if f.err != nil {
		return nil, f.err
	}
	data, ok := f.records[q.String()]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, q)
	}
	return json.RawMessage(data), nil
}

func (f *fakeGetter) count(key string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[key]
}

var fixtures = map[string]string{
	"species/halfling": `{"index":"halfling","name":"Halfling","type":"Humanoid","size":"Small","speed":30,
		"traits":[{"index":"brave","name":"Brave"},{"index":"luck","name":"Luck"}]}`,
	"species/human": `{"index":"human","name":"Human","speed":30,
		"size_options":{"from":{"options":[{"size":"Small"},{"size":"Medium"}]}}}`,
	"traits/brave": `{"index":"brave","name":"Brave","description":"Advantage against Frightened."}`,
	"traits/luck":  `{"index":"luck","name":"Luck","description":"Reroll a 1."}`,
	"classes/wizard": `{"index":"wizard","name":"Wizard","hit_die":6,
		"class_levels":"/api/2024/classes/wizard/levels",
		"saving_throws":[{"index":"int","name":"INT"},{"index":"wis","name":"WIS"}]}`,
	"/api/2024/classes/wizard/levels/1": `{"level":1,"features":[{"index":"wizard-arcane-recovery"}]}`,
	"features/wizard-arcane-recovery":   `{"index":"wizard-arcane-recovery","name":"Arcane Recovery","level":{"index":"wizard-1"},"description":"Regain slots."}`,
	"feats/magic-initiate":              `{"index":"magic-initiate","name":"Magic Initiate","description":"Two cantrips."}`,
	"species":                           `{"count":2,"results":[{"index":"halfling","name":"Halfling"},{"index":"human","name":"Human"}]}`,
}

func TestRecordsDecode(t *testing.T) {
	l := NewLibrary(newFake(fixtures))

	c, err := l.Class(class.Wizard)
	if err != nil || c.HitDie != 6 || len(c.SavingThrows) != 2 {
		t.Fatalf("Class = %+v, %v", c, err)
	}
	f, err := l.Feat(feat.MagicInitiate)
	if err != nil || f.Description != "Two cantrips." {
		t.Fatalf("Feat = %+v, %v", f, err)
	}
	refs, err := l.List("species")
	if err != nil || len(refs) != 2 || refs[1].Index != "human" {
		t.Fatalf("List = %+v, %v", refs, err)
	}
}

func TestSizes(t *testing.T) {
	l := NewLibrary(newFake(fixtures))
	h, _ := l.Species(species.Halfling)
	hu, _ := l.Species(species.Human)
	if fmt.Sprint(h.Sizes()) != "[Small]" || fmt.Sprint(hu.Sizes()) != "[Small Medium]" {
		t.Fatalf("sizes = %v / %v", h.Sizes(), hu.Sizes())
	}
}

func TestCombinedLookups(t *testing.T) {
	l := NewLibrary(newFake(fixtures))

	traits, err := l.SpeciesTraits(species.Halfling)
	if err != nil || len(traits) != 2 || traits[1].Description != "Reroll a 1." {
		t.Fatalf("SpeciesTraits = %+v, %v", traits, err)
	}
	feats, err := l.ClassFeatures(class.Wizard, 1)
	if err != nil || len(feats) != 1 || feats[0].Name != "Arcane Recovery" {
		t.Fatalf("ClassFeatures = %+v, %v", feats, err)
	}
}

func TestCombinedLookupIsAllOrNothing(t *testing.T) {
	recs := map[string]string{}
	for k, v := range fixtures {
		recs[k] = v
	}
	delete(recs, "traits/luck")
	l := NewLibrary(newFake(recs))

	if traits, err := l.SpeciesTraits(species.Halfling); err == nil || traits != nil {
		t.Fatalf("got %+v, %v; want an error and no partial list", traits, err)
	}
}

func TestCaching(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	for range 3 {
		if _, err := l.Species(species.Halfling); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.count("species/halfling"); n != 1 {
		t.Fatalf("fetched %d times, want 1", n)
	}
}

func TestNoChoiceMakesNoRequest(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	if _, err := l.Class(class.None); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := l.Trait(""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("made requests: %v", f.calls)
	}
}

func TestCooldownAfterUnavailable(t *testing.T) {
	f := newFake(fixtures)
	f.err = fmt.Errorf("%w: refused", ErrUnavailable)
	now := time.Unix(0, 0)
	l := NewLibrary(f)
	l.st.now = func() time.Time { return now }

	if _, err := l.Species(species.Halfling); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	// During the cooldown nothing reaches the service.
	now = now.Add(10 * time.Second)
	if _, err := l.Feat(feat.Alert); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if len(f.calls) != 1 {
		t.Fatalf("calls during cooldown: %v", f.calls)
	}
	// Afterwards the service is tried again, and used once it's back.
	f.err = nil
	now = now.Add(time.Minute)
	if _, err := l.Species(species.Halfling); err != nil {
		t.Fatalf("after cooldown: %v", err)
	}
}

func TestNotFoundDoesNotTriggerCooldown(t *testing.T) {
	f := newFake(fixtures)
	l := NewLibrary(f)
	if _, err := l.Trait("no-such-trait"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := l.Species(species.Halfling); err != nil {
		t.Fatalf("a missing record blocked other lookups: %v", err)
	}
}

func TestConcurrentLookupsShareOneRequest(t *testing.T) {
	f := newFake(fixtures)
	f.delay = 50 * time.Millisecond
	l := NewLibrary(f)

	var wg sync.WaitGroup
	var failures atomic.Int32
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := l.Species(species.Halfling); err != nil {
				failures.Add(1)
			}
		}()
	}
	wg.Wait()
	if failures.Load() != 0 || f.count("species/halfling") != 1 {
		t.Fatalf("failures=%d requests=%d", failures.Load(), f.count("species/halfling"))
	}
}
