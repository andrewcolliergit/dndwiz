package sheet

import (
	"strings"
	"testing"

	"dndwiz/character"
	"dndwiz/character/alignment"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/score"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
)

func fullCharacter() character.Character {
	c := character.NewCharacter()
	c.Name = "Vex"
	c.Class = class.Wizard
	c.PrimaryAbilities = class.Get(class.Wizard).PrimaryAbility.From
	c.SetSpecies(species.Dragonborn)
	c.DraconicAncestry = draconic.Gold
	c.Size = species.Get(species.Dragonborn).Size[0]
	c.Background = background.Sage
	c.Alignment = alignment.NeutralGood
	c.AbilityScoreMethod = score.StdArray
	c.AbilityScore = class.Get(class.Wizard).StdArray
	return c
}

func TestFullSheet(t *testing.T) {
	c := fullCharacter()
	md := Markdown(&c)

	for _, want := range []string{
		"# Vex\n",
		"*Sage • Gold Dragonborn Wizard*",
		"## Ability Scores",
		"| **Intelligence (INT)** | 15 | +2 |",
		"| Strength (STR) | 8 | -1 |",
		"Method: Standard Array. Primary abilities are in bold.",
		"## Class: Wizard",
		"- **Hit Point Die:** D6 per Wizard level",
		"## Species: Gold Dragonborn",
		"- **Draconic Ancestry:** Gold (Fire damage)",
		"- **Speed:** 30 feet",
		"## Background: Sage",
		"- **Feat:** Magic Initiate",
		"## Alignment\n\n**Neutral Good**",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("sheet is missing %q\n\n%s", want, md)
		}
	}
}

func TestBlankSheetHasOnlyTheName(t *testing.T) {
	c := character.NewCharacter()
	md := Markdown(&c)
	if md != "# New Adventurer\n" {
		t.Fatalf("blank sheet = %q", md)
	}
}

func TestPartialRollShowsDashes(t *testing.T) {
	c := character.NewCharacter()
	c.AbilityScoreMethod = score.Roll
	c.AbilityScore = score.Ability{14, 0, 0, 0, 0, 0}
	md := Markdown(&c)
	if !strings.Contains(md, "| Strength (STR) | 14 | +2 |") || !strings.Contains(md, "| Dexterity (DEX) | - | - |") {
		t.Fatal(md)
	}
	if strings.Contains(md, "Primary abilities") {
		t.Fatal("no primary abilities chosen, so none should be mentioned")
	}
}

func TestNameIsEscaped(t *testing.T) {
	c := character.NewCharacter()
	c.Name = "*Bold* | #1 [link](x)\n# Heading"
	md := Markdown(&c)
	want := `# \*Bold\* \| \#1 \[link\](x) \# Heading` + "\n"
	if md != want {
		t.Fatalf("got %q\nwant %q", md, want)
	}

	c.Name = "   "
	if !strings.HasPrefix(Markdown(&c), "# Unnamed Adventurer") {
		t.Fatal("blank name not replaced")
	}
}

func TestTitle(t *testing.T) {
	c := character.Character{Name: "Vex"}
	if Title(&c) != "Vex - Character Sheet" {
		t.Fatal(Title(&c))
	}
}
