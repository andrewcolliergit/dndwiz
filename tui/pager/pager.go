// Package pager
package pager

import tea "github.com/charmbracelet/bubbletea"

type (
	CurrentView   int
	SwitchViewMsg CurrentView
	RefreshMsg    struct{}
	ResetViewMsg  struct{}
)

const (
	Title CurrentView = iota
	NameInput
	Charsheet
	ClassSelection
	ClassAbilitiesSelection
	SpeciesSizeSelection
	SpeciesSelection
	BackgroundSelection
	AlignmentSelection
	SpeciesAncestrySelection
	SpeciesLineageSelection
	SpeciesSubspeciesSelection
	SkillSelection
	AbilityScoresMethodSelection
	AbilityScoresRoll
	AbilityScoresBuy
)

var parent = map[CurrentView]CurrentView{
	// Top-level editors
	ClassSelection:               Charsheet,
	SpeciesSelection:             Charsheet,
	BackgroundSelection:          Charsheet,
	AlignmentSelection:           Charsheet,
	SkillSelection:               Charsheet,
	AbilityScoresMethodSelection: Charsheet,

	// Sub-pages
	ClassAbilitiesSelection:    ClassSelection,
	SpeciesSizeSelection:       SpeciesSelection,
	SpeciesAncestrySelection:   SpeciesSelection,
	SpeciesLineageSelection:    SpeciesSelection,
	SpeciesSubspeciesSelection: SpeciesSelection,
	AbilityScoresRoll:          AbilityScoresMethodSelection,
	AbilityScoresBuy:           AbilityScoresMethodSelection,
}

func SwitchTo(v CurrentView) tea.Cmd {
	return func() tea.Msg {
		return SwitchViewMsg(v)
	}
}

func Parent(v CurrentView) (CurrentView, bool) {
	p, ok := parent[v]
	return p, ok
}

type GoUpMsg struct{}

func Up() tea.Cmd {
	return func() tea.Msg { return GoUpMsg{} }
}

type (
	OpenModalMsg  struct{ Model tea.Model }
	CloseModalMsg struct{}
)

func OpenModal(m tea.Model) tea.Cmd {
	return func() tea.Msg { return OpenModalMsg{Model: m} }
}

func CloseModal() tea.Cmd {
	return func() tea.Msg { return CloseModalMsg{} }
}

// EnteredMsg is sent to a view each time it becomes the current view, so a
// cached view can restart anything that stopped while it was hidden.
type EnteredMsg struct{}

// NewCharacterMsg asks the root to replace the character with a blank one
// and drop every cached view, then open the character sheet.
type NewCharacterMsg struct{}

func NewCharacter() tea.Cmd {
	return func() tea.Msg { return NewCharacterMsg{} }
}

func ResetView() tea.Cmd {
	return func() tea.Msg { return ResetViewMsg{} }
}
