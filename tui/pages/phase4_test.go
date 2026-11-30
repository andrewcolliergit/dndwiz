package pages

import (
	"strings"
	"testing"

	"dndwiz/character"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	"dndwiz/character/species/subspecies"
	"dndwiz/tui/pager"

	tea "github.com/charmbracelet/bubbletea"
)

func target(t *testing.T, cmd tea.Cmd) pager.CurrentView {
	t.Helper()
	msg, ok := cmd().(pager.SwitchViewMsg)
	if !ok {
		t.Fatalf("not a view switch: %T", cmd())
	}
	return pager.CurrentView(msg)
}

func TestSpeciesFlow(t *testing.T) {
	cases := []struct {
		s    species.Species
		want pager.CurrentView
	}{
		{species.Gnome, pager.SpeciesSubspeciesSelection},
		{species.Goliath, pager.SpeciesSubspeciesSelection},
		{species.Tiefling, pager.SpeciesSizeSelection}, // size first
		{species.Human, pager.SpeciesSizeSelection},
		{species.Dragonborn, pager.SpeciesAncestrySelection},
		{species.Elf, pager.SpeciesLineageSelection},
		{species.Dwarf, pager.Charsheet},
	}
	for _, tc := range cases {
		c := character.NewCharacter()
		if got := target(t, SpeciesSelectionConfig.OnSelect(&c, tc.s)); got != tc.want {
			t.Errorf("%s: went to %v, want %v", species.Get(tc.s).Name, got, tc.want)
		}
	}

	// After choosing a size, a Tiefling picks a legacy and a Human is done.
	c := character.NewCharacter()
	SpeciesSelectionConfig.OnSelect(&c, species.Tiefling)
	if got := target(t, SpeciesSizeConfig.OnSelect(&c, "Small (about 2-4 feet tall)")); got != pager.SpeciesSubspeciesSelection {
		t.Errorf("Tiefling after size: %v", got)
	}
	SpeciesSelectionConfig.OnSelect(&c, species.Human)
	if got := target(t, SpeciesSizeConfig.OnSelect(&c, "Medium (about 4-7 feet tall)")); got != pager.Charsheet {
		t.Errorf("Human after size: %v", got)
	}
}

func TestSubspeciesScreen(t *testing.T) {
	old := API
	API = nil
	t.Cleanup(func() { API = old })

	c := character.NewCharacter()
	c.SetSpecies(species.Goliath)
	items := SubspeciesConfig.GetItems(&c)
	if len(items) != 6 || items[0].Label != "Cloud's Jaunt" {
		t.Fatalf("items = %+v", items)
	}
	if title := SubspeciesConfig.MenuTitleFunc(&c); title != "Choose Giant Ancestry" {
		t.Errorf("title = %q", title)
	}
	panel := SubspeciesConfig.Content(&c, subspecies.Infernal, 60)
	if !strings.Contains(panel, "Fire Bolt") || !strings.Contains(panel, "Hellish Rebuke") {
		t.Errorf("Infernal panel:\n%s", panel)
	}

	SubspeciesConfig.OnSelect(&c, subspecies.StonesEndurance)
	if c.Subspecies != subspecies.StonesEndurance {
		t.Fatal("choice not saved")
	}
	c.Name = "Grum"
	if p := displayCharacterOverview(&c, 80); !strings.Contains(p, "Stone Goliath") || !strings.Contains(p, "Giant Ancestry: Stone's Endurance") {
		t.Errorf("sheet doesn't show the option:\n%s", p)
	}
}

func key(s string) tea.KeyMsg {
	switch s {
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestSkillsScreen(t *testing.T) {
	c := character.NewCharacter()
	c.SetClass(class.Wizard)         // Arcana, History, Insight, Investigation, Medicine, Nature, Religion
	c.SetBackground(background.Sage) // Arcana, History
	var m tea.Model = NewSkillsModel(&c)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})

	m, _ = m.Update(key("enter")) // Arcana: from the background
	if len(c.ClassSkills) != 0 || !strings.Contains(m.View(), "already comes from your background") {
		t.Fatalf("background skill was chosen: %v", c.ClassSkills)
	}

	m, _ = m.Update(key("down"))
	m, _ = m.Update(key("down"))
	m, _ = m.Update(key("enter")) // Insight
	m, _ = m.Update(key("down"))
	m, _ = m.Update(key("enter")) // Investigation: the last pick moves to Done
	if !c.HasClassSkill(skill.Insight) || !c.HasClassSkill(skill.Investigation) {
		t.Fatalf("ClassSkills = %v", c.ClassSkills)
	}
	if !m.(skillsModel).onDone() {
		t.Fatal("cursor didn't move to Done")
	}
	_, cmd := m.Update(key("enter"))
	if cmd == nil || target(t, cmd) != pager.Charsheet {
		t.Fatal("Done didn't return to the sheet")
	}
	if skillsDesc(&c) != "2 chosen" {
		t.Errorf("menu desc = %q", skillsDesc(&c))
	}
}

func TestSkillsDoneWhileIncomplete(t *testing.T) {
	c := character.NewCharacter()
	c.SetClass(class.Rogue) // choose 4
	var m tea.Model = NewSkillsModel(&c)
	for range len(class.Get(class.Rogue).SkillProficiency.From) {
		m, _ = m.Update(key("down"))
	}
	m, cmd := m.Update(key("enter"))
	if cmd != nil || !strings.Contains(m.View(), "Choose 4 more first") {
		t.Fatal("Done should wait for all choices")
	}
	if skillsDesc(&c) != "0 of 4 chosen (incomplete)" {
		t.Errorf("menu desc = %q", skillsDesc(&c))
	}
}

func TestSkillBonusOnSheet(t *testing.T) {
	c := character.NewCharacter()
	c.Name = "Vex"
	c.SetClass(class.Wizard)
	c.SetBackground(background.Sage)
	c.AbilityScore = class.Get(class.Wizard).StdArray // INT 15 (+2)
	c.ToggleClassSkill(skill.Insight)                 // WIS 14 (+2)
	p := displayCharacterOverview(&c, 100)
	for _, want := range []string{"Arcana +4", "Insight +4", "History +4"} {
		if !strings.Contains(p, want) {
			t.Errorf("sheet is missing %q", want)
		}
	}
}

func TestNoClassSkillsScreen(t *testing.T) {
	c := character.NewCharacter()
	m := NewSkillsModel(&c)
	if !strings.Contains(m.View(), "Choose a class first") {
		t.Fatal(m.View())
	}
}
