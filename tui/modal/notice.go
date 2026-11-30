// Package modal/notice.go
package modal

import (
	"dndwiz/tui/pager"
	"dndwiz/tui/style"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type NoticeOptions struct {
	Title, Body string
	ButtonLabel string  // defaults to "OK"
	OnClose     tea.Cmd // runs after the modal closes
	Width       int     // body width; defaults to 30
}

type notice struct{ opts NoticeOptions }

func Notice(o NoticeOptions) tea.Cmd {
	if o.ButtonLabel == "" {
		o.ButtonLabel = "OK"
	}
	if o.Width == 0 {
		o.Width = 30
	}
	return pager.OpenModal(notice{opts: o})
}

func (m notice) Init() tea.Cmd { return nil }

func (m notice) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "enter", "esc", " ", "y":
			return m, tea.Sequence(pager.CloseModal(), m.opts.OnClose)
		}
	}
	return m, nil
}

func (m notice) View() string {
	body := lipgloss.JoinVertical(lipgloss.Left,
		style.Title.Render(m.opts.Title),
		style.TypesetBody(m.opts.Body, m.opts.Width),
		"",
		style.Label.Render("[ "+m.opts.ButtonLabel+" ]"),
	)
	// Popup has a fixed width; widen it for notices that ask for more room,
	// such as one showing a file path. Width includes the 2+2 padding.
	return style.Popup.Width(max(36, m.opts.Width+4)).Render(body)
}

func (m notice) Help() []style.Hint {
	return []style.Hint{
		{
			Key:  "enter",
			Desc: "ok",
		},
	}
}

// busy is a notice with no button, shown while background work runs. The
// root replaces it when the work finishes; ctrl+c still quits.
type busy struct{ title, body string }

// Busy returns a modal that shows title and body and ignores keys.
func Busy(title, body string) tea.Model { return busy{title, body} }

func (m busy) Init() tea.Cmd                       { return nil }
func (m busy) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (m busy) Help() []style.Hint                  { return nil }

func (m busy) View() string {
	return style.Popup.Render(lipgloss.JoinVertical(lipgloss.Left,
		style.Title.Render(m.title),
		style.TypesetBody(m.body, 30),
	))
}
