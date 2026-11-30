package dndapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/feat"
	"dndwiz/character/species"
)

// Library looks up typed records, caching every successful result for the
// life of the program (the rules data never changes). After the service is
// found to be unavailable, lookups fail at once for Cooldown instead of each
// waiting on a dead service. It is safe for concurrent use.
type Library struct {
	src      Getter
	cooldown time.Duration
	now      func() time.Time // for tests

	mu        sync.Mutex
	cache     map[string]json.RawMessage
	inflight  map[string]*call
	downUntil time.Time
}

// call lets concurrent lookups of the same record share one request.
type call struct {
	done chan struct{}
	data json.RawMessage
	err  error
}

// NewLibrary returns a Library reading from src.
func NewLibrary(src Getter) *Library {
	return &Library{
		src:      src,
		cooldown: 30 * time.Second,
		now:      time.Now,
		cache:    map[string]json.RawMessage{},
		inflight: map[string]*call{},
	}
}

// New returns a Library backed by the dnd-api service at addr (DefaultAddr
// when empty).
func New(addr string) *Library { return NewLibrary(NewClient(addr)) }

// get returns the raw JSON for q from the cache or the service.
func (l *Library) get(q Query) (json.RawMessage, error) {
	key := q.String()

	l.mu.Lock()
	if data, ok := l.cache[key]; ok {
		l.mu.Unlock()
		return data, nil
	}
	if l.now().Before(l.downUntil) {
		l.mu.Unlock()
		return nil, fmt.Errorf("%w (retrying after a pause)", ErrUnavailable)
	}
	if c, ok := l.inflight[key]; ok {
		l.mu.Unlock()
		<-c.done
		return c.data, c.err
	}
	c := &call{done: make(chan struct{})}
	l.inflight[key] = c
	l.mu.Unlock()

	c.data, c.err = l.src.Get(q)

	l.mu.Lock()
	delete(l.inflight, key)
	switch {
	case c.err == nil:
		l.cache[key] = c.data
	case errors.Is(c.err, ErrUnavailable):
		l.downUntil = l.now().Add(l.cooldown)
	}
	l.mu.Unlock()
	close(c.done)
	return c.data, c.err
}

// fetch decodes q's record into out.
func (l *Library) fetch(q Query, out any) error {
	if q.Index == "" && q.Path == "" && q.Resource == "" {
		return fmt.Errorf("%w: empty query", ErrNotFound)
	}
	data, err := l.get(q)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decoding %s: %w", q, err)
	}
	return nil
}

func (l *Library) record(resource, index string, out any) error {
	if index == "" {
		return fmt.Errorf("%w: no %s chosen", ErrNotFound, resource)
	}
	return l.fetch(Query{Resource: resource, Index: index}, out)
}

// --- Records ---

func (l *Library) Class(c class.Class) (Class, error) {
	var r Class
	return r, l.record("classes", ClassIndex(c), &r)
}

func (l *Library) Species(s species.Species) (Species, error) {
	var r Species
	return r, l.record("species", SpeciesIndex(s), &r)
}

func (l *Library) Background(b background.Background) (Background, error) {
	var r Background
	return r, l.record("backgrounds", BackgroundIndex(b), &r)
}

func (l *Library) Feat(f feat.Feat) (Feat, error) {
	var r Feat
	return r, l.record("feats", FeatIndex(f), &r)
}

// Subspecies takes an API index; see AncestryIndex and LineageIndex.
func (l *Library) Subspecies(index string) (Subspecies, error) {
	var r Subspecies
	return r, l.record("subspecies", index, &r)
}

func (l *Library) Trait(index string) (Trait, error) {
	var r Trait
	return r, l.record("traits", index, &r)
}

func (l *Library) Alignment(index string) (Alignment, error) {
	var r Alignment
	return r, l.record("alignments", index, &r)
}

// List returns the records of a resource, e.g. List("species").
func (l *Library) List(resource string) ([]Ref, error) {
	var r list
	return r.Results, l.fetch(Query{Resource: resource}, &r)
}

// --- Combined lookups ---
//
// These gather several records. They return all of them or an error, so a
// screen never shows a half-filled list; the caller falls back to local data.

// SpeciesTraits returns the full text of each of the species' traits.
func (l *Library) SpeciesTraits(s species.Species) ([]Trait, error) {
	sp, err := l.Species(s)
	if err != nil {
		return nil, err
	}
	return l.traits(sp.Traits)
}

// SubspeciesTraits returns the full text of a subspecies' traits.
func (l *Library) SubspeciesTraits(index string) ([]Trait, error) {
	sub, err := l.Subspecies(index)
	if err != nil {
		return nil, err
	}
	return l.traits(sub.Traits)
}

func (l *Library) traits(refs []Ref) ([]Trait, error) {
	out := make([]Trait, 0, len(refs))
	for _, ref := range refs {
		t, err := l.Trait(ref.Index)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// ClassFeatures returns the features a class gains at level.
func (l *Library) ClassFeatures(c class.Class, level int) ([]Feature, error) {
	cls, err := l.Class(c)
	if err != nil {
		return nil, err
	}
	if cls.ClassLevels == "" {
		return nil, fmt.Errorf("%w: %s has no level table", ErrNotFound, cls.Name)
	}
	// Use the API's own link so this works whichever ruleset the service runs.
	var lv classLevel
	if err := l.fetch(Query{Path: fmt.Sprintf("%s/%d", cls.ClassLevels, level)}, &lv); err != nil {
		return nil, err
	}
	out := make([]Feature, 0, len(lv.Features))
	for _, ref := range lv.Features {
		var f Feature
		if err := l.fetch(Query{Resource: "features", Index: ref.Index}, &f); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}
