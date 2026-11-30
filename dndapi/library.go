package dndapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"dndwiz/character/alignment"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/feat"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
	elven "dndwiz/character/species/elven_lineage"
	"dndwiz/character/species/subspecies"
)

// ErrNotLoaded comes from a cache-only Library (see Cached) when a record
// hasn't been fetched yet. The record is queued, so it will arrive soon.
var ErrNotLoaded = errors.New("not loaded from the D&D API yet")

// Library looks up typed records, caching every result for the life of the
// program (the rules data never changes). After the service is found to be
// unavailable, lookups fail at once for Cooldown instead of each waiting on a
// dead service. It is safe for concurrent use.
//
// A Library made by New fetches whatever it's asked for, which can take
// seconds. Screens use Cached instead, which never waits: it answers from the
// cache, or returns ErrNotLoaded and puts the record at the front of the fetch
// queue, which FetchNext works through in the background.
type Library struct {
	st        *store
	cacheOnly bool
}

type store struct {
	src      Getter
	cooldown time.Duration
	now      func() time.Time // for tests

	mu        sync.Mutex
	cache     map[string]json.RawMessage
	missing   map[string]error // records the API doesn't have, so we stop asking
	inflight  map[string]*call
	downUntil time.Time

	queue      []func() error // background fetches, from QueueAll
	wanted     []Query        // records a screen asked for; fetched first
	wantedKeys map[string]bool
}

// call lets concurrent lookups of the same record share one request.
type call struct {
	done chan struct{}
	data json.RawMessage
	err  error
}

// NewLibrary returns a Library reading from src.
func NewLibrary(src Getter) *Library {
	return &Library{st: &store{
		src:        src,
		cooldown:   30 * time.Second,
		now:        time.Now,
		cache:      map[string]json.RawMessage{},
		missing:    map[string]error{},
		inflight:   map[string]*call{},
		wantedKeys: map[string]bool{},
	}}
}

// New returns a Library backed by the dnd-api service at addr (DefaultAddr
// when empty).
func New(addr string) *Library { return NewLibrary(NewClient(addr)) }

// Cached returns a view of the same cache that never waits on the service.
func (l *Library) Cached() *Library { return &Library{st: l.st, cacheOnly: true} }

// Cooldown is how long lookups fail fast after the service is unavailable.
func (l *Library) Cooldown() time.Duration { return l.st.cooldown }

// get returns the raw JSON for q from the cache or the service.
func (l *Library) get(q Query) (json.RawMessage, error) {
	st, key := l.st, q.String()

	st.mu.Lock()
	if data, ok := st.cache[key]; ok {
		st.mu.Unlock()
		return data, nil
	}
	if err, ok := st.missing[key]; ok {
		st.mu.Unlock()
		return nil, err
	}
	if l.cacheOnly {
		if !st.wantedKeys[key] {
			st.wantedKeys[key] = true
			st.wanted = append(st.wanted, q)
		}
		st.mu.Unlock()
		return nil, fmt.Errorf("%w: %s", ErrNotLoaded, q)
	}
	if st.now().Before(st.downUntil) {
		st.mu.Unlock()
		return nil, fmt.Errorf("%w (retrying after a pause)", ErrUnavailable)
	}
	if c, ok := st.inflight[key]; ok {
		st.mu.Unlock()
		<-c.done
		return c.data, c.err
	}
	c := &call{done: make(chan struct{})}
	st.inflight[key] = c
	st.mu.Unlock()

	c.data, c.err = st.src.Get(q)

	st.mu.Lock()
	delete(st.inflight, key)
	switch {
	case c.err == nil:
		st.cache[key] = c.data
	case errors.Is(c.err, ErrUnavailable):
		st.downUntil = st.now().Add(st.cooldown)
	default:
		st.missing[key] = c.err // 404 or a bad reply: asking again won't help
	}
	st.mu.Unlock()
	close(c.done)
	return c.data, c.err
}

// fetch decodes q's record into out.
func (l *Library) fetch(q Query, out any) error {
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

// --- Background fetching ---

// QueueAll queues every record dndwiz shows, for FetchNext to work through.
func (l *Library) QueueAll() {
	full := &Library{st: l.st}
	var jobs []func() error
	add := func(f func() error) { jobs = append(jobs, f) }

	for i := range class.GetAll() {
		c := class.Class(i + 1)
		add(func() error { _, err := full.ClassFeatures(c, 1); return err })
	}
	for i := range species.GetAll() {
		s := species.Species(i + 1)
		add(func() error { _, err := full.SpeciesTraits(s); return err })
	}
	for i := range draconic.GetAll() {
		idx := AncestryIndex(draconic.Ancestry(i + 1))
		add(func() error { _, err := full.SubspeciesTraits(idx); return err })
	}
	for i := range elven.GetAll() {
		idx := LineageIndex(elven.Lineage(i + 1))
		add(func() error { _, err := full.SubspeciesTraits(idx); return err })
	}
	for _, sub := range subspecies.All() {
		idx := SubspeciesIndex(sub)
		add(func() error { _, err := full.SubspeciesTraits(idx); return err })
	}
	for i := range background.GetAll() {
		b := background.Background(i + 1)
		add(func() error {
			if _, err := full.Background(b); err != nil {
				return err
			}
			_, err := full.Feat(background.Get(b).Feat)
			return err
		})
	}
	for i := range alignment.GetAll() {
		idx := AlignmentIndex(alignment.Alignment(i + 1))
		add(func() error { _, err := full.Alignment(idx); return err })
	}

	l.st.mu.Lock()
	l.st.queue = append(l.st.queue, jobs...)
	l.st.mu.Unlock()
}

// Pending reports whether anything is waiting to be fetched.
func (l *Library) Pending() bool {
	l.st.mu.Lock()
	defer l.st.mu.Unlock()
	return len(l.st.wanted)+len(l.st.queue) > 0
}

// FetchNext fetches the next queued record, taking ones a screen asked for
// first. It reports whether more work remains. ErrUnavailable means the
// service is down: the work stays queued, so call FetchNext again after
// Cooldown. Other errors (a record the API lacks) drop that job.
func (l *Library) FetchNext() (more bool, err error) {
	st := l.st
	full := &Library{st: st}

	st.mu.Lock()
	if st.now().Before(st.downUntil) {
		st.mu.Unlock()
		return true, fmt.Errorf("%w (retrying after a pause)", ErrUnavailable)
	}
	var job func() error
	var requeue func()
	switch {
	case len(st.wanted) > 0:
		q := st.wanted[0]
		st.wanted = st.wanted[1:]
		delete(st.wantedKeys, q.String())
		job = func() error { _, err := full.get(q); return err }
		requeue = func() {
			if !st.wantedKeys[q.String()] {
				st.wantedKeys[q.String()] = true
				st.wanted = append([]Query{q}, st.wanted...)
			}
		}
	case len(st.queue) > 0:
		job = st.queue[0]
		st.queue = st.queue[1:]
		requeue = func() { st.queue = append([]func() error{job}, st.queue...) }
	default:
		st.mu.Unlock()
		return false, nil
	}
	st.mu.Unlock()

	err = job()

	st.mu.Lock()
	defer st.mu.Unlock()
	if errors.Is(err, ErrUnavailable) {
		requeue()
		return true, err
	}
	return len(st.wanted)+len(st.queue) > 0, nil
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

func (l *Library) Skill(s skill.Skill) (Skill, error) {
	var r Skill
	return r, l.record("skills", SkillIndex(s), &r)
}

func (l *Library) Alignment(index string) (Alignment, error) {
	var r Alignment
	return r, l.record("alignments", index, &r)
}

// List returns the records of a resource, e.g. List("species").
func (l *Library) List(resource string) ([]Ref, error) {
	if resource == "" {
		return nil, fmt.Errorf("%w: empty resource", ErrNotFound)
	}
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
	refs := make([]Ref, len(sub.Traits))
	for i, t := range sub.Traits {
		refs[i] = t.Ref
	}
	return l.traits(refs)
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
