package sheet

import (
	"strings"
	"testing"

	"dndwiz/dndapi"
)

func TestMarkdownWithDetails(t *testing.T) {
	c := fullCharacter()
	d := Details{
		ClassFeatures:    []dndapi.Feature{{Name: "Arcane Recovery", Description: "First line.\nSecond line."}},
		SpeciesTraits:    []dndapi.Trait{{Name: "Draconic Flight", Description: "You can fly."}},
		SubspeciesTraits: []dndapi.Trait{{Name: "Breath Weapon: Fire", Description: "Exhale fire."}},
		Feat:             &dndapi.Feat{Name: "Magic Initiate", Description: "**Two Cantrips.** Learn two."},
	}
	md := MarkdownWith(&c, d)
	for _, want := range []string{
		"### Level 1 Features\n\n**Arcane Recovery.** First line.\n\nSecond line.",
		"### Species Traits\n\n**Draconic Flight.** You can fly.",
		"### Ancestry Traits\n\n**Breath Weapon: Fire.** Exhale fire.",
		"### Feat: Magic Initiate\n\n**Two Cantrips.** Learn two.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q\n\n%s", want, md)
		}
	}
	// The class features follow the class section, before the species.
	if strings.Index(md, "### Level 1 Features") > strings.Index(md, "## Species") {
		t.Error("class features are out of place")
	}
	if Markdown(&c) != MarkdownWith(&c, Details{}) {
		t.Error("Markdown should equal MarkdownWith with no details")
	}
}

func TestGatherWithoutLibrary(t *testing.T) {
	c := fullCharacter()
	if d := Gather(nil, &c); d.Feat != nil || d.SpeciesTraits != nil {
		t.Fatalf("Gather(nil) = %+v", d)
	}
}

func TestSlashTablesBecomeTables(t *testing.T) {
	got := paragraphs("Choose a dragon.\nDraconic Ancestors\nDragon / Damage Type\nBlack / Acid\nGold / Fire\nThen continue.")
	want := "Choose a dragon.\n\nDraconic Ancestors\n\n" +
		"| Dragon | Damage Type |\n|---|---|\n| Black | Acid |\n| Gold | Fire |\n\nThen continue."
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	// A single line with a slash is just text.
	if p := paragraphs("Hit Points / Level"); p != "Hit Points / Level" {
		t.Fatal(p)
	}
}
