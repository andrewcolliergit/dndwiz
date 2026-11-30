package subspecies

import (
	"testing"

	"dndwiz/character/species"
)

func TestEveryOptionBelongsToOneGroup(t *testing.T) {
	seen := map[Subspecies]int{}
	for _, g := range groups {
		for _, o := range g.Options {
			seen[o]++
		}
	}
	for _, s := range All() {
		if seen[s] != 1 {
			t.Errorf("%s is in %d groups", Get(s).Name, seen[s])
		}
		if Get(s).APIIndex == "" || Get(s).Benefit == "" || Get(s).Tagline == "" {
			t.Errorf("%s is missing data: %+v", Get(s).Name, Get(s))
		}
	}
}

func TestFor(t *testing.T) {
	cases := map[species.Species]int{species.Gnome: 2, species.Goliath: 6, species.Tiefling: 3}
	for s, n := range cases {
		g, ok := For(s)
		if !ok || len(g.Options) != n || g.Species != s {
			t.Errorf("For(%v) = %+v, %v", s, g, ok)
		}
	}
	for _, s := range []species.Species{species.None, species.Human, species.Dragonborn, species.Elf} {
		if _, ok := For(s); ok {
			t.Errorf("%v shouldn't have an option here", s)
		}
	}
	if Get(Subspecies(99)).Name != "None" {
		t.Error("out-of-range Get should be None")
	}
}
