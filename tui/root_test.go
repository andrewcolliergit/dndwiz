package tui

import (
	"testing"

	"dndwiz/character"
	"dndwiz/character/class"
	"dndwiz/tui/pager"
)

func TestNewCharacterStartsFresh(t *testing.T) {
	c := character.NewCharacter()
	cfg := Config{Character: &c}
	m := model{config: &cfg}
	m.initView(pager.Charsheet)
	m.initView(pager.ClassSelection)

	c.Name, c.Class = "Old Hero", class.Wizard
	oldID := c.ID

	next, _ := m.Update(pager.NewCharacterMsg{})
	nm := next.(model)

	if c.Name != "New Adventurer" || c.Class != class.None || c.ID == oldID {
		t.Fatalf("character not reset: %+v", c)
	}
	if nm.state != pager.Charsheet {
		t.Fatalf("state = %v, want Charsheet", nm.state)
	}
	if _, cached := nm.viewCache[pager.ClassSelection]; cached {
		t.Fatal("old views are still cached")
	}
}
