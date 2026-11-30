package dndapi

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-zeromq/zmq4"

	"dndwiz/character/alignment"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/feat"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
	elven "dndwiz/character/species/elven_lineage"
)

// fakeService answers each request with reply(query).
func fakeService(t *testing.T, reply func(Query) string) string {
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
			var q Query
			json.Unmarshal(msg.Bytes(), &q)
			if rep.Send(zmq4.NewMsgString(reply(q))) != nil {
				return
			}
		}
	}()
	return "tcp://" + rep.Addr().String()
}

func TestClientReplies(t *testing.T) {
	var got Query
	addr := fakeService(t, func(q Query) string {
		got = q
		switch q.Index {
		case "luck":
			return `{"status":"ok","data":{"index":"luck","name":"Luck"}}`
		case "gone":
			return `{"status":"error","code":404,"message":"Not found"}`
		case "offline":
			return `{"status":"error","code":502,"message":"Could not reach upstream API"}`
		case "broken":
			return `{"status":"error","code":500,"message":"Internal service error"}`
		}
		return "not json"
	})
	c := Client{Addr: addr, Timeout: 2 * time.Second}

	data, err := c.Get(Query{Resource: "traits", Index: "luck"})
	if err != nil || !strings.Contains(string(data), `"Luck"`) {
		t.Fatalf("Get = %s, %v", data, err)
	}
	if got != (Query{Resource: "traits", Index: "luck"}) {
		t.Fatalf("service received %+v", got)
	}

	checks := []struct {
		index string
		want  error
	}{{"gone", ErrNotFound}, {"offline", ErrUnavailable}}
	for _, ck := range checks {
		if _, err := c.Get(Query{Resource: "traits", Index: ck.index}); !errors.Is(err, ck.want) {
			t.Errorf("%s: err = %v, want %v", ck.index, err, ck.want)
		}
	}
	for _, idx := range []string{"broken", "garbage"} {
		_, err := c.Get(Query{Resource: "traits", Index: idx})
		if err == nil || errors.Is(err, ErrUnavailable) || errors.Is(err, ErrNotFound) {
			t.Errorf("%s: err = %v, want a plain error", idx, err)
		}
	}
}

func TestClientServiceDown(t *testing.T) {
	_, err := Client{Addr: "tcp://127.0.0.1:1", Timeout: time.Second}.Get(Query{Resource: "species"})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestQueryJSON(t *testing.T) {
	b, _ := json.Marshal(Query{Resource: "species", Index: "elf"})
	if string(b) != `{"resource":"species","index":"elf"}` {
		t.Fatal(string(b))
	}
	b, _ = json.Marshal(Query{Path: "/api/2024/classes/wizard/levels/1"})
	if string(b) != `{"path":"/api/2024/classes/wizard/levels/1"}` {
		t.Fatal(string(b))
	}
}

// TestLiveService checks every local ID against a running dnd-api (2024
// rules). Skipped unless DNDWIZ_LIVE_API is set:
//
//	DNDWIZ_LIVE_API=1 go test ./dndapi -run Live -v
func TestLiveService(t *testing.T) {
	if os.Getenv("DNDWIZ_LIVE_API") == "" {
		t.Skip("set DNDWIZ_LIVE_API=1 with dnd-api running on " + DefaultAddr)
	}
	l := New(os.Getenv("DNDWIZ_API_ADDR"))

	indexes := func(resource string) map[string]bool {
		refs, err := l.List(resource)
		if err != nil {
			t.Fatalf("List(%s): %v", resource, err)
		}
		m := map[string]bool{}
		for _, r := range refs {
			m[r.Index] = true
		}
		return m
	}
	check := func(resource string, local []string) {
		have := indexes(resource)
		for _, idx := range local {
			if !have[idx] {
				t.Errorf("%s: the API has no %q", resource, idx)
			}
		}
	}

	var ids []string
	for c := class.Barbarian; c <= class.Wizard; c++ {
		ids = append(ids, ClassIndex(c))
	}
	check("classes", ids)

	ids = nil
	for s := species.Dragonborn; s <= species.Tiefling; s++ {
		ids = append(ids, SpeciesIndex(s))
	}
	if !indexes("species")["goliath"] {
		t.Fatal("no Goliath: is dnd-api running with DND_API_VERSION=2024?")
	}
	check("species", ids)

	ids = nil
	for b := background.Acolyte; b <= background.Soldier; b++ {
		ids = append(ids, BackgroundIndex(b))
	}
	check("backgrounds", ids)

	ids = nil
	for f := feat.Alert; f <= feat.Skilled; f++ {
		ids = append(ids, FeatIndex(f))
	}
	check("feats", ids)

	ids = nil
	for a := alignment.LawfulGood; a <= alignment.ChaoticEvil; a++ {
		ids = append(ids, AlignmentIndex(a))
	}
	check("alignments", ids)

	ids = nil
	for s := skill.Acrobatics; s <= skill.Survival; s++ {
		ids = append(ids, SkillIndex(s))
	}
	check("skills", ids)

	ids = nil
	for a := draconic.Black; a <= draconic.White; a++ {
		ids = append(ids, AncestryIndex(a))
	}
	for _, ln := range []elven.Lineage{elven.Drow, elven.HighElf, elven.WoodElf} {
		ids = append(ids, LineageIndex(ln))
	}
	check("subspecies", ids)

	// Every record the app maps to must decode into its Go type.
	for b := background.Acolyte; b <= background.Soldier; b++ {
		if r, err := l.Background(b); err != nil || r.Feat.Index == "" || len(r.AbilityScores) != 3 {
			t.Errorf("Background(%s) = %+v, %v", BackgroundIndex(b), r, err)
		}
	}
	for f := feat.Alert; f <= feat.Skilled; f++ {
		if r, err := l.Feat(f); err != nil || r.Description == "" {
			t.Errorf("Feat(%s) = %+v, %v", FeatIndex(f), r, err)
		}
	}
	for a := alignment.LawfulGood; a <= alignment.ChaoticEvil; a++ {
		if r, err := l.Alignment(AlignmentIndex(a)); err != nil || r.Description == "" {
			t.Errorf("Alignment(%s) = %+v, %v", AlignmentIndex(a), r, err)
		}
	}
	for _, idx := range ids { // the ancestries and lineages from above
		if r, err := l.SubspeciesTraits(idx); err != nil || len(r) == 0 {
			t.Errorf("SubspeciesTraits(%s) = %+v, %v", idx, r, err)
		}
	}
	for c := class.Barbarian; c <= class.Wizard; c++ {
		if r, err := l.Class(c); err != nil || r.HitDie == 0 || r.ClassLevels == "" {
			t.Errorf("Class(%s) = %+v, %v", ClassIndex(c), r, err)
		}
	}
	for s := species.Dragonborn; s <= species.Tiefling; s++ {
		if r, err := l.Species(s); err != nil || len(r.Sizes()) == 0 || r.Speed == 0 {
			t.Errorf("Species(%s) = %+v, %v", SpeciesIndex(s), r, err)
		}
	}

	traits, err := l.SpeciesTraits(species.Dragonborn)
	if err != nil || len(traits) == 0 || traits[0].Description == "" {
		t.Fatalf("SpeciesTraits = %+v, %v", traits, err)
	}
	t.Logf("Dragonborn traits: %d, first: %s", len(traits), traits[0].Name)

	feats, err := l.ClassFeatures(class.Wizard, 1)
	if err != nil || len(feats) == 0 {
		t.Fatalf("ClassFeatures = %+v, %v", feats, err)
	}
	t.Logf("Wizard level 1: %d features, first: %s", len(feats), feats[0].Name)
}
