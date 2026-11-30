package pages

import (
	"testing"

	"dndwiz/character"
	"dndwiz/character/ability"
	"dndwiz/character/score"
	"dndwiz/tui/pager"

	tea "github.com/charmbracelet/bubbletea"
)

func press(m tea.Model, keys ...string) tea.Model {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "right":
			msg = tea.KeyMsg{Type: tea.KeyRight}
		}
		m, _ = m.Update(msg)
	}
	return m
}

func TestBuyRaiseToFifteenCostsNine(t *testing.T) {
	c := character.NewCharacter()
	m := press(NewBuyModel(&c), "up", "up", "up", "up", "up", "up", "up").(buyModel)

	if got := c.AbilityScore[ability.Strength-1]; got != 15 {
		t.Fatalf("STR = %d, want 15", got)
	}
	if m.points != abilityPointBuyBudget-9 {
		t.Fatalf("points = %d, want %d", m.points, abilityPointBuyBudget-9)
	}
}

func TestBuyRefundRestoresBudget(t *testing.T) {
	c := character.NewCharacter()
	m := press(NewBuyModel(&c), "up", "up", "up", "up", "up", "up", "up",
		"down", "down", "down", "down", "down", "down", "down").(buyModel)

	if m.points != abilityPointBuyBudget || c.AbilityScore[ability.Strength-1] != 8 {
		t.Fatalf("after full refund: points=%d STR=%d", m.points, c.AbilityScore[ability.Strength-1])
	}
}

func TestBuyCanSpendExactBudget(t *testing.T) {
	// 15, 15, 15, 8, 8, 8 costs exactly 27.
	c := character.NewCharacter()
	ups := []string{"up", "up", "up", "up", "up", "up", "up"}
	var keys []string
	for i := range 3 {
		if i > 0 {
			keys = append(keys, "right")
		}
		keys = append(keys, ups...)
	}
	m := press(NewBuyModel(&c), keys...).(buyModel)

	if m.points != 0 {
		t.Fatalf("points = %d, want 0", m.points)
	}
	if want := (score.Ability{15, 15, 15, 8, 8, 8}); c.AbilityScore != want {
		t.Fatalf("scores = %v, want %v", c.AbilityScore, want)
	}
}

func TestBuyResetAfterOtherMethod(t *testing.T) {
	c := character.NewCharacter()
	m := press(NewBuyModel(&c), "up", "up")

	c.AbilityScore = score.Ability{15, 14, 13, 12, 10, 8} // e.g. Standard Array applied
	m, _ = m.Update(pager.ResetViewMsg{})

	if bm := m.(buyModel); bm.points != abilityPointBuyBudget {
		t.Fatalf("points = %d, want %d", bm.points, abilityPointBuyBudget)
	}
	if c.AbilityScore != (score.Ability{8, 8, 8, 8, 8, 8}) {
		t.Fatalf("scores = %v, want all 8", c.AbilityScore)
	}
}

func TestBuyHelpPageIsRecognised(t *testing.T) {
	var m tea.Model = NewBuyModel(new(character.Character))
	hp, ok := m.(interface {
		HelpPage() (string, func(int) string, bool)
	})
	if !ok {
		t.Fatal("buyModel does not implement the root helpPager interface")
	}
	if _, build, ok := hp.HelpPage(); !ok || build(40) == "" {
		t.Fatal("help page is empty")
	}
}
