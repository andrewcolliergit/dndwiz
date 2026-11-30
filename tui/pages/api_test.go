package pages

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"dndwiz/character"
	"dndwiz/character/species"
	"dndwiz/dndapi"
)

type mapGetter map[string]string

func (g mapGetter) Get(q dndapi.Query) (json.RawMessage, error) {
	if d, ok := g[q.String()]; ok {
		return json.RawMessage(d), nil
	}
	return nil, fmt.Errorf("%w: %s", dndapi.ErrNotFound, q)
}

var halfling = mapGetter{
	"species/halfling": `{"index":"halfling","name":"Halfling","traits":[{"index":"luck"}]}`,
	"traits/luck":      `{"index":"luck","name":"Luck","description":"When you roll a **1**, reroll it."}`,
}

func speciesPanel(c *character.Character) string {
	return SpeciesSelectionConfig.Content(c, species.Halfling, 60)
}

func TestSpeciesPanelFallsBackThenFillsIn(t *testing.T) {
	old := API
	t.Cleanup(func() { API = old })
	c := character.NewCharacter()

	API = nil // no service configured: local trait names only
	if p := speciesPanel(&c); !strings.Contains(p, "Naturally Stealthy") || strings.Contains(p, "Loading") {
		t.Fatalf("local panel:\n%s", p)
	}

	lib := dndapi.NewLibrary(halfling)
	API = lib.Cached()
	if p := speciesPanel(&c); !strings.Contains(p, "Naturally Stealthy") || !strings.Contains(p, "Loading full rules text") {
		t.Fatalf("panel while loading:\n%s", p)
	}

	// As in the app: redraw, and if that asked for something, fetch it.
	for range 10 {
		speciesPanel(&c)
		if !lib.Pending() {
			break
		}
		lib.FetchNext()
	}
	p := speciesPanel(&c)
	if !strings.Contains(p, "When you roll a 1, reroll it.") || strings.Contains(p, "Loading") {
		t.Fatalf("panel after loading:\n%s", p)
	}
}
