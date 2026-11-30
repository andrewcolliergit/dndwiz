package dndapi

import (
	"strings"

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

// These map dndwiz's own IDs to the API's indexes. An empty string means the
// value has no API record (None, or out of range).

func ClassIndex(c class.Class) string {
	if c == class.None {
		return ""
	}
	return slug(class.Get(c).Name)
}

func SpeciesIndex(s species.Species) string {
	if s == species.None {
		return ""
	}
	return slug(species.Get(s).Name)
}

func BackgroundIndex(b background.Background) string {
	if b == background.None {
		return ""
	}
	return slug(background.Get(b).Name)
}

func FeatIndex(f feat.Feat) string {
	if f == feat.None {
		return ""
	}
	return slug(f.String())
}

func AlignmentIndex(a alignment.Alignment) string {
	if a == alignment.None {
		return ""
	}
	return slug(alignment.Get(a).Name)
}

func SkillIndex(s skill.Skill) string {
	if s == skill.None {
		return ""
	}
	return slug(skill.Get(s).Name)
}

func AncestryIndex(a draconic.Ancestry) string {
	if a == draconic.None {
		return ""
	}
	return "draconic-ancestor-" + slug(draconic.Get(a).Name)
}

// The local lineage names ("Drow Elf") don't follow the API's pattern.
var lineageIndex = map[elven.Lineage]string{
	elven.Drow:    "elven-lineage-drow",
	elven.HighElf: "elven-lineage-high-elf",
	elven.WoodElf: "elven-lineage-wood-elf",
}

func LineageIndex(l elven.Lineage) string { return lineageIndex[l] }

// SubspeciesIndex covers Gnomish Lineage, Giant Ancestry, and Fiendish Legacy.
func SubspeciesIndex(s subspecies.Subspecies) string { return subspecies.Get(s).APIIndex }

// slug turns "Sleight of Hand" into "sleight-of-hand".
func slug(name string) string {
	name = strings.ToLower(strings.ReplaceAll(name, "'", ""))
	return strings.Join(strings.Fields(name), "-")
}
