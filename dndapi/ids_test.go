package dndapi

import (
	"testing"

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

func TestIndexes(t *testing.T) {
	cases := []struct{ got, want string }{
		{ClassIndex(class.Wizard), "wizard"},
		{SpeciesIndex(species.Dragonborn), "dragonborn"},
		{BackgroundIndex(background.Sage), "sage"},
		{FeatIndex(feat.MagicInitiate), "magic-initiate"},
		{FeatIndex(feat.SavageAttacker), "savage-attacker"},
		{AlignmentIndex(alignment.ChaoticGood), "chaotic-good"},
		{AlignmentIndex(alignment.Neutral), "neutral"},
		{SkillIndex(skill.SleightOfHand), "sleight-of-hand"},
		{SkillIndex(skill.AnimalHandling), "animal-handling"},
		{AncestryIndex(draconic.Gold), "draconic-ancestor-gold"},
		{LineageIndex(elven.HighElf), "elven-lineage-high-elf"},
		{SubspeciesIndex(subspecies.StonesEndurance), "giant-ancestry-stones-endurance"},
		{SubspeciesIndex(subspecies.None), ""},
		{ClassIndex(class.None), ""},
		{LineageIndex(elven.Lineage(elven.None)), ""},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
