package sheet

import (
	"strings"
	"testing"

	"dndwiz/character/skill"
	"dndwiz/character/species"
	"dndwiz/character/species/subspecies"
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
	// The background's feat stays with its background, before the skills.
	if strings.Index(md, "### Feat:") > strings.Index(md, "## Skill Proficiencies") {
		t.Error("feat is separated from its background")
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

func TestSubspeciesAndSkillsOnSheet(t *testing.T) {
	c := fullCharacter() // Gold Dragonborn Wizard, Sage
	c.SetSpecies(species.Tiefling)
	c.Size = species.Get(species.Tiefling).Size[1]
	c.Subspecies = subspecies.Infernal
	c.ToggleClassSkill(skill.Insight)

	md := MarkdownWith(&c, Details{SubspeciesTraits: []dndapi.Trait{{Name: "Fire Bolt", Description: "You know it."}}})
	for _, want := range []string{
		"*Sage • Infernal Tiefling Wizard*",
		"- **Fiendish Legacy:** Infernal. You have Resistance to Fire damage",
		"Level 3: Hellish Rebuke. Level 5: Darkness.",
		"### Fiendish Legacy Traits",
		"## Skill Proficiencies",
		"| Arcana | INT | +4 | Background |",
		"| Insight | WIS | +4 | Class |",
		"1 more class skill still to choose.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q\n\n%s", want, md)
		}
	}
}
