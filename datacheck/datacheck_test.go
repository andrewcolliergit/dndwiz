package datacheck

import (
	"os"
	"strings"
	"testing"

	"dndwiz/dndapi"
)

func TestSplitOptions(t *testing.T) {
	cases := map[string][]string{
		"(a) Spear, 5 Daggers; or (b) 50 GP":                        {" Spear, 5 Daggers; or ", " 50 GP"},
		"Choose A or B: (A) Quarterstaff, Robe, 8 GP; or (B) 50 GP": {" Quarterstaff, Robe, 8 GP; or ", " 50 GP"},
	}
	for in, want := range cases {
		got := splitOptions(in)
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("splitOptions(%q) = %q", in, got)
		}
	}
}

func TestNormalize(t *testing.T) {
	cases := [][2]string{
		{"Artisan’s Tools, and 11 GP", "artisan's tools 11 gp"},
		{"Gaming Set (same as above), Quiver", "gaming set quiver"},
		{"chosen for the tool proficiency above, Pack", "chosen for the tool proficiency pack"},
		{"100GP", "100gp"}, // spacing still matters: "100GP" is not "100 GP"
	}
	for _, c := range cases {
		if got := normalize(c[0]); got != c[1] {
			t.Errorf("normalize(%q) = %q, want %q", c[0], got, c[1])
		}
	}
	if normalizeQuotes("life -- and") != "life—and" {
		t.Error("double dash not matched to an em dash")
	}
}

func TestKeywords(t *testing.T) {
	if got := armorKeywords("All armor, shields"); got != "light, medium, heavy, shields" {
		t.Errorf("all armor = %q", got)
	}
	if got := armorKeywords("Light and Medium armor and Shields"); got != "light, medium, shields" {
		t.Errorf("local armor = %q", got)
	}
	// "Light property" in the weapons text must not count as light armor:
	// weapons and armor are checked separately.
	if got := weaponKeywords("Simple weapons and Martial weapons that have the Light property"); got != "simple, martial" {
		t.Errorf("weapons = %q", got)
	}
	if got := traitName("Darkvision (60 ft.)"); got != "Darkvision" {
		t.Errorf("traitName = %q", got)
	}
}

func TestExpectedDifferencesAreTagged(t *testing.T) {
	c := &checker{}
	c.diff("class monk", "weapon proficiencies", "simple, martial", "simple")
	c.diff("class wizard", "hit die", "8", "6")
	c.diff("class wizard", "speed", "30", "30") // equal: not reported

	if len(c.out) != 2 {
		t.Fatalf("got %d mismatches: %+v", len(c.out), c.out)
	}
	bad := Unexpected(c.out)
	if len(bad) != 1 || bad[0].Field != "hit die" {
		t.Fatalf("unexpected = %+v", bad)
	}
	if !strings.Contains(c.out[0].String(), "expected:") {
		t.Errorf("expected reason not printed:\n%s", c.out[0])
	}
}

// TestLiveDataMatchesAPI fails on any unexpected difference between the local
// tables and the D&D API. Skipped unless DNDWIZ_LIVE_API is set:
//
//	DNDWIZ_LIVE_API=1 go test ./datacheck -run Live -v
func TestLiveDataMatchesAPI(t *testing.T) {
	if os.Getenv("DNDWIZ_LIVE_API") == "" {
		t.Skip("set DNDWIZ_LIVE_API=1 with dnd-api running on " + dndapi.DefaultAddr)
	}
	ms, err := Check(dndapi.New(os.Getenv("DNDWIZ_API_ADDR")))
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	for _, m := range ms {
		if m.Expected != "" {
			t.Logf("expected difference:\n%s", m)
		}
	}
	for _, m := range Unexpected(ms) {
		t.Errorf("\n%s", m)
	}
}
