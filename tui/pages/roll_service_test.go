package pages

import (
	"sync"
	"testing"

	"dndwiz/character"
	"dndwiz/dice"
	"dndwiz/tui/pager"

	tea "github.com/charmbracelet/bubbletea"
)

// scriptedRoller returns the queued totals in order, from the dice service.
type scriptedRoller struct {
	mu     sync.Mutex
	totals [][]int
	calls  []dice.Request
}

func (s *scriptedRoller) Roll(r dice.Request) (dice.Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, r)
	next := s.totals[0]
	s.totals = s.totals[1:]
	return dice.Result{Totals: next, Source: dice.SourceService}, nil
}

var enterKey = tea.KeyMsg{Type: tea.KeyEnter}

// run delivers msg and returns the model with the result of any roller
// request fed back in, skipping spin ticks.
func run(t *testing.T, m tea.Model, msg tea.Msg) tea.Model {
	t.Helper()
	m, cmd := m.Update(msg)
	if cmd == nil {
		return m
	}
	switch out := cmd().(type) {
	case dieRolledMsg, scoresRolledMsg:
		m, _ = m.Update(out)
	case tea.BatchMsg:
		for _, c := range out {
			if c == nil {
				continue
			}
			switch r := c().(type) {
			case dieRolledMsg, scoresRolledMsg:
				m, _ = m.Update(r)
			}
		}
	}
	return m
}

func TestManualRollUsesTheRoller(t *testing.T) {
	// One set: dice 6, 2, 5, 4 -> drop the 2 -> 15.
	r := &scriptedRoller{totals: [][]int{{6}, {2}, {5}, {4}}}
	c := character.NewCharacter()
	var m tea.Model = NewRollModel(&c, r)

	m, _ = m.Update(enterKey) // intro: Roll is selected, dice start spinning
	for range 4 {
		m = run(t, m, enterKey) // stop a die; the roller answers
	}

	rm := m.(rollModel)
	if rm.dice != [4]int{6, 2, 5, 4} || rm.rolled[0] != 15 || rm.dropped != 1 {
		t.Fatalf("dice=%v rolled=%v dropped=%d", rm.dice, rm.rolled, rm.dropped)
	}
	if len(r.calls) != 4 || r.calls[0] != oneD6 {
		t.Fatalf("roller calls = %v", r.calls)
	}
	if !rm.hasSource || rm.source != dice.SourceService {
		t.Fatal("source not recorded")
	}
	if h := rm.Help(); h[len(h)-1].Desc != "dice service" {
		t.Fatalf("help bar = %v", h)
	}
}

func TestAutoRollUsesTheRoller(t *testing.T) {
	r := &scriptedRoller{totals: [][]int{{18, 17, 16, 15, 14, 13}}}
	c := character.NewCharacter()
	var m tea.Model = NewRollModel(&c, r)

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = run(t, m, enterKey)

	if c.RolledAbilityScores != [6]int{18, 17, 16, 15, 14, 13} || m.(rollModel).phase != phaseAssign {
		t.Fatalf("rolled=%v phase=%v", c.RolledAbilityScores, m.(rollModel).phase)
	}
	if len(r.calls) != 1 || r.calls[0] != abilityScores {
		t.Fatalf("roller calls = %v", r.calls)
	}
}

func TestStaleRollIsIgnored(t *testing.T) {
	r := &scriptedRoller{totals: [][]int{{6}, {3}}}
	c := character.NewCharacter()
	var m tea.Model = NewRollModel(&c, r)
	m, _ = m.Update(enterKey)

	m, first := m.Update(enterKey) // ask for die 1
	stale := first()
	m, _ = m.Update(pager.EnteredMsg{}) // leave and come back: the request is re-sent

	m, _ = m.Update(stale) // the first reply arrives late
	if rm := m.(rollModel); rm.dieIndex != 0 || !rm.awaitingDie {
		t.Fatalf("stale reply was used: dieIndex=%d awaiting=%v", rm.dieIndex, rm.awaitingDie)
	}
}

func TestEnterWhileWaitingDoesNotAskTwice(t *testing.T) {
	r := &scriptedRoller{totals: [][]int{{6}}}
	c := character.NewCharacter()
	var m tea.Model = NewRollModel(&c, r)
	m, _ = m.Update(enterKey)

	m, cmd := m.Update(enterKey)
	if cmd == nil {
		t.Fatal("no request sent")
	}
	if _, again := m.Update(enterKey); again != nil {
		t.Fatal("a second request was sent while waiting")
	}
}
