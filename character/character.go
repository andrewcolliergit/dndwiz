// Package character/character.go
package character

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"slices"
	"strings"

	"dndwiz/character/ability"
	"dndwiz/character/alignment"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/score"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
	elven "dndwiz/character/species/elven_lineage"
	"dndwiz/character/species/subspecies"
)

type CharacterID string

type Character struct {
	ID                  CharacterID
	Name                string
	Class               class.Class
	Species             species.Species
	DraconicAncestry    draconic.Ancestry
	ElvenLineage        elven.Lineage
	Subspecies          subspecies.Subspecies // Gnome, Goliath, and Tiefling options
	Size                string
	Background          background.Background
	PrimaryAbilities    ability.Abilities
	AbilityScore        score.Ability
	RolledAbilityScores [6]int // the character's one set of rolls; zero until rolled
	AbilityScoreMethod  score.Method
	ClassSkills         []skill.Skill // skill proficiencies chosen from the class's list
	Alignment           alignment.Alignment
}

func generateRandomID() CharacterID {
	bytes := make([]byte, 32)
	cryptoRand.Read(bytes)
	return CharacterID(hex.EncodeToString(bytes))
}

func NewCharacter() Character {
	return Character{
		ID:   generateRandomID(),
		Name: "New Adventurer",
		// RolledAbilityScores stays empty until the player rolls.
	}
}

func (c *Character) HasPrimaryAbility(a ability.Ability) bool {
	return slices.Contains(c.PrimaryAbilities, a)
}

func (c *Character) SetSpecies(s species.Species) {
	c.Species = s
	c.DraconicAncestry = draconic.None
	c.ElvenLineage = elven.None
	c.Subspecies = subspecies.None
}

// SetClass changes the class. Skill choices from another class's list are
// dropped, since they may not be on the new class's list.
func (c *Character) SetClass(cl class.Class) {
	if c.Class != cl {
		c.ClassSkills = nil
	}
	c.Class = cl
}

// SetBackground changes the background and drops any class skill choices the
// new background already gives, so the player can choose others.
func (c *Character) SetBackground(b background.Background) {
	c.Background = b
	c.ClassSkills = slices.DeleteFunc(c.ClassSkills, c.HasBackgroundSkill)
}

// HasBackgroundSkill reports whether the background gives skill s.
func (c *Character) HasBackgroundSkill(s skill.Skill) bool {
	if c.Background == background.None {
		return false
	}
	skills := background.Get(c.Background).Skills
	return slices.Contains(skills[:], s)
}

// HasClassSkill reports whether s is one of the chosen class skills.
func (c *Character) HasClassSkill(s skill.Skill) bool {
	return slices.Contains(c.ClassSkills, s)
}

// ToggleClassSkill adds s to the class skill choices, or removes it if it's
// already chosen. It refuses skills the class can't pick, skills the
// background already gives, and picks beyond the class's limit.
func (c *Character) ToggleClassSkill(s skill.Skill) bool {
	if i := slices.Index(c.ClassSkills, s); i >= 0 {
		c.ClassSkills = slices.Delete(c.ClassSkills, i, i+1)
		return true
	}
	sp := class.Get(c.Class).SkillProficiency
	if c.Class == class.None || !slices.Contains(sp.From, s) || c.HasBackgroundSkill(s) ||
		len(c.ClassSkills) >= sp.Has {
		return false
	}
	c.ClassSkills = append(c.ClassSkills, s)
	return true
}

// SkillsToChoose is how many class skills are still to be picked.
func (c *Character) SkillsToChoose() int {
	if c.Class == class.None {
		return 0
	}
	return max(class.Get(c.Class).SkillProficiency.Has-len(c.ClassSkills), 0)
}

// SkillProficiencies lists every skill the character is proficient in, from
// the background and the class, in alphabetical order.
func (c *Character) SkillProficiencies() []skill.Skill {
	var out []skill.Skill
	if c.Background != background.None {
		skills := background.Get(c.Background).Skills
		out = append(out, skills[:]...)
	}
	for _, s := range c.ClassSkills {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b skill.Skill) int {
		return strings.Compare(skill.Get(a).Name, skill.Get(b).Name)
	})
	return out
}
