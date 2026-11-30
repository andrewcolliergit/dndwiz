package pages

import (
	"testing"

	"dndwiz/character"
	"dndwiz/character/score"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
	"dndwiz/dice"
	"dndwiz/tui/pager"

	tea "github.com/charmbracelet/bubbletea"
)

// Leaving Roll at the intro, applying Standard Array, then auto-rolling used to panic.
func TestRollAfterStandardArrayDoesNotCrash(t *testing.T) {
	c := character.NewCharacter()
	var m tea.Model = NewRollModel(&c, dice.Local{})
	c.AbilityScore = score.Ability{15, 14, 13, 12, 10, 8}
	m, _ = m.Update(pager.ResetViewMsg{})

	if c.AbilityScore != (score.Ability{}) {
		t.Fatalf("reset left scores %v", c.AbilityScore)
	}

	enter := tea.KeyMsg{Type: tea.KeyEnter}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // auto-roll
	m, cmd := m.Update(enter)                       // auto-roll asks the roller
	m, _ = m.Update(cmd())                          // scores arrive: start assigning
	m, _ = m.Update(enter)                          // pick STR
	m, _ = m.Update(enter)                          // place a roll

	if c.AbilityScore[0] != c.RolledAbilityScores[0] {
		t.Fatalf("STR = %d, want %d", c.AbilityScore[0], c.RolledAbilityScores[0])
	}
}

func TestChangingSpeciesClearsAncestry(t *testing.T) {
	c := character.NewCharacter()
	SpeciesSelectionConfig.OnSelect(&c, species.Dragonborn)
	c.DraconicAncestry = draconic.Ancestry(1)

	SpeciesSelectionConfig.OnSelect(&c, species.Dwarf)
	if c.DraconicAncestry != draconic.None {
		t.Fatalf("ancestry still %v after switching to Dwarf", c.DraconicAncestry)
	}
}

func TestAbilityScoresDesc(t *testing.T) {
	cases := []struct {
		method score.Method
		scores score.Ability
		want   string
	}{
		{score.None, score.Ability{}, "None"},
		{score.StdArray, score.Ability{15, 14, 13, 12, 10, 8}, "Standard Array"},
		{score.PointBuy, score.Ability{8, 8, 8, 8, 8, 8}, "Point Buy (incomplete)"},
		{score.PointBuy, score.Ability{15, 15, 15, 8, 8, 8}, "Point Buy"},
		{score.Roll, score.Ability{14, 0, 0, 0, 0, 0}, "Rolled (incomplete)"},
		{score.Roll, score.Ability{14, 12, 11, 10, 9, 8}, "Rolled"},
	}
	for _, tc := range cases {
		c := character.Character{AbilityScoreMethod: tc.method, AbilityScore: tc.scores}
		if got := abilityScoresDesc(&c); got != tc.want {
			t.Errorf("%v %v: got %q, want %q", tc.method, tc.scores, got, tc.want)
		}
	}
}

func TestAllEightScoresStillShow(t *testing.T) {
	c := character.Character{AbilityScore: score.Ability{8, 8, 8, 8, 8, 8}}
	if !hasAbilityScores(&c) {
		t.Fatal("a sheet of all 8s should still show its scores")
	}
}
