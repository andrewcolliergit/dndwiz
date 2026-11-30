package character

import (
	"slices"
	"testing"

	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	"dndwiz/character/species/subspecies"
)

func TestToggleClassSkill(t *testing.T) {
	c := NewCharacter()
	if c.ToggleClassSkill(skill.Arcana) {
		t.Fatal("chose a skill with no class")
	}

	c.SetClass(class.Wizard)         // choose 2 from Arcana, History, Insight, ...
	c.SetBackground(background.Sage) // gives Arcana and History

	if c.ToggleClassSkill(skill.Arcana) {
		t.Error("chose a skill the background already gives")
	}
	if c.ToggleClassSkill(skill.Stealth) {
		t.Error("chose a skill that's not on the Wizard list")
	}
	if !c.ToggleClassSkill(skill.Insight) || !c.ToggleClassSkill(skill.Medicine) {
		t.Fatal("couldn't choose valid skills")
	}
	if c.ToggleClassSkill(skill.Nature) {
		t.Error("chose a third skill when the class allows two")
	}
	if c.SkillsToChoose() != 0 {
		t.Errorf("SkillsToChoose = %d", c.SkillsToChoose())
	}
	if !c.ToggleClassSkill(skill.Insight) || c.HasClassSkill(skill.Insight) || c.SkillsToChoose() != 1 {
		t.Error("unchoosing didn't work")
	}

	want := []skill.Skill{skill.Arcana, skill.History, skill.Medicine} // alphabetical
	if got := c.SkillProficiencies(); !slices.Equal(got, want) {
		t.Errorf("SkillProficiencies = %v, want %v", got, want)
	}
}

func TestSetClassAndBackgroundKeepSkillsValid(t *testing.T) {
	c := NewCharacter()
	c.SetClass(class.Wizard)
	c.ToggleClassSkill(skill.Arcana)
	c.ToggleClassSkill(skill.Insight)

	c.SetClass(class.Wizard) // same class: choices stay
	if len(c.ClassSkills) != 2 {
		t.Fatal("re-choosing the same class dropped skills")
	}

	c.SetBackground(background.Sage) // now gives Arcana itself
	if !slices.Equal(c.ClassSkills, []skill.Skill{skill.Insight}) {
		t.Fatalf("after Sage: %v", c.ClassSkills)
	}

	c.SetClass(class.Rogue) // different list
	if c.ClassSkills != nil {
		t.Fatalf("after changing class: %v", c.ClassSkills)
	}
}

func TestSetSpeciesClearsOption(t *testing.T) {
	c := NewCharacter()
	c.SetSpecies(species.Gnome)
	c.Subspecies = subspecies.RockGnome
	c.SetSpecies(species.Goliath)
	if c.Subspecies != subspecies.None {
		t.Fatal("old species option kept")
	}
}
