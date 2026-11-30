// Package tui
package tui

import (
	"errors"
	"path/filepath"

	"dndwiz/character"
	"dndwiz/dice"
	"dndwiz/pdfexport"
	"dndwiz/sheet"
	dialog "dndwiz/tui/modal"
	"dndwiz/tui/pager"
	content "dndwiz/tui/pages"
	"dndwiz/tui/shell"
	"dndwiz/tui/style"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type (
	Config struct {
		Character *character.Character
		Roller    dice.Roller // nil means local dice only
		Exporter  Exporter    // nil disables Export PDF
		ExportDir string      // where PDFs go; empty means the current folder
	}

	// Exporter writes Markdown as a PDF at path and returns the path written.
	Exporter interface {
		Export(markdown, path, title string) (string, error)
	}

	exportStartMsg struct{}
	exportDoneMsg  struct {
		path string
		err  error
	}

	model struct {
		config                *Config
		state                 pager.CurrentView
		currentModel          tea.Model
		modal                 tea.Model
		viewCache             map[pager.CurrentView]tea.Model
		termWidth, termHeight int
	}
)

func (m model) Init() tea.Cmd { return nil }

// Helper to initialize/refresh views based on state
func (m *model) initView(v pager.CurrentView) {
	m.state = v

	if cachedModel, exists := m.viewCache[v]; exists {
		m.currentModel = cachedModel
	} else {
		switch v {
		case pager.Title:
			m.currentModel = shell.NewShell(m.config.Character, content.TitleConfig)
		case pager.Charsheet:
			m.currentModel = shell.NewShell(m.config.Character, content.CharsheetConfig)
		case pager.ClassSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.ClassSelectionConfig)
		case pager.ClassAbilitiesSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.PrimaryAbilityConfig)
		case pager.SpeciesSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.SpeciesSelectionConfig)
		case pager.SpeciesSizeSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.SpeciesSizeConfig)
		case pager.SpeciesAncestrySelection:
			m.currentModel = shell.NewShell(m.config.Character, content.DraconicAncestryConfig)
		case pager.SpeciesLineageSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.ElvenLineageConfig)
		case pager.BackgroundSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.BackgroundSelectionConfig)
		case pager.AlignmentSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.AlignmentSelectionConfig)
		case pager.AbilityScoresMethodSelection:
			m.currentModel = shell.NewShell(m.config.Character, content.AbilityScoreMethodConfig)
		case pager.AbilityScoresRoll:
			m.currentModel = content.NewRollModel(m.config.Character, m.config.Roller)
		case pager.AbilityScoresBuy:
			m.currentModel = content.NewBuyModel(m.config.Character)
		}

		if m.viewCache == nil {
			m.viewCache = make(map[pager.CurrentView]tea.Model)
		}
	}

	m.viewCache[v] = m.currentModel

	if m.termWidth > 0 && m.termHeight > 0 {
		m.propagateSize()
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case pager.OpenModalMsg:
		m.modal = msg.Model
		if m.termWidth > 0 {
			m.modal, _ = m.modal.Update(m.bodySize())
		}
		return m, m.modal.Init()

	case pager.CloseModalMsg:
		m.modal = nil
		return m, func() tea.Msg { return pager.RefreshMsg{} }

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.modal != nil {
			m.modal, cmd = m.modal.Update(msg)
			return m, cmd
		}

		if msg.String() == "?" {
			if hp, ok := m.currentModel.(helpPager); ok {
				if title, body, ok := hp.HelpPage(); ok {
					return m, dialog.HelpPage(title, body)
				}
			}
			return m, nil
		}

		if msg.String() == "esc" {
			switch m.state {
			case pager.Charsheet:
				var export tea.Cmd
				if m.config.Exporter != nil {
					export = func() tea.Msg { return exportStartMsg{} }
				}
				return m, dialog.Pause(export)
			case pager.AbilityScoresRoll:
				// the roll model decides: notice first, or leave immediately
			default:
				return m, pager.Up()
			}
		}

	case tea.WindowSizeMsg:
		m.termWidth, m.termHeight = msg.Width, msg.Height
		m.propagateSize()
		return m, nil

	case pager.GoUpMsg:
		return m.up()

	case pager.SwitchViewMsg:
		return m.switchView(pager.CurrentView(msg))

	case exportStartMsg:
		return m.startExport()

	case exportDoneMsg:
		return m, exportResult(msg)

	case pager.NewCharacterMsg:
		// Reset in place: every view holds this same pointer.
		*m.config.Character = character.NewCharacter()
		m.viewCache = nil
		return m.switchView(pager.Charsheet)
	}

	if m.currentModel != nil {
		m.currentModel, cmd = m.currentModel.Update(msg)

		if m.viewCache != nil {
			m.viewCache[m.state] = m.currentModel
		}
	}

	return m, cmd
}

func (m model) View() string {
	bodyH := max(m.termHeight-helpHeight, 1)

	var body string
	var src tea.Model
	switch {
	case m.modal != nil:
		body, src = style.ModalStyle(m.termWidth, bodyH, m.modal.View()), m.modal
	case m.currentModel != nil:
		body, src = m.currentModel.View(), m.currentModel
	default:
		return "UNKNOWN VIEW"
	}

	var hints []style.Hint
	if h, ok := src.(helper); ok {
		hints = h.Help()
	}

	// Pad the body to full height so the bar is pinned to the last row.
	body = lipgloss.NewStyle().Height(bodyH).Render(body)
	return lipgloss.JoinVertical(lipgloss.Left, body, style.TypesetHelpBar(m.termWidth, hints))
}

func NewProgram(cfg *Config) *tea.Program {
	m := model{
		config: cfg,
		state:  pager.Title,
	}
	m.initView(pager.Title)
	return tea.NewProgram(m, tea.WithAltScreen())
}

// -- Helper Methods --

const helpHeight = 1

// helper is implemented by any view or modal that wants hints in the bar.
type helper interface{ Help() []style.Hint }

// helpPager is implemented by views that have a help page.
type helpPager interface {
	HelpPage() (title string, build func(width int) string, ok bool)
}

// bodySize is what children see: the terminal minus the help bar.
func (m model) bodySize() tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: m.termWidth, Height: max(m.termHeight-helpHeight, 1)}
}

func (m *model) propagateSize() {
	if m.currentModel != nil {
		m.currentModel, _ = m.currentModel.Update(m.bodySize())
	}
	if m.modal != nil {
		m.modal, _ = m.modal.Update(m.bodySize())
	}
}

func (m *model) up() (tea.Model, tea.Cmd) {
	p, ok := pager.Parent(m.state)
	if !ok {
		return *m, nil
	}
	return m.switchView(p)
}

// switchView makes page current and tells it so with EnteredMsg.
func (m *model) switchView(page pager.CurrentView) (tea.Model, tea.Cmd) {
	m.initView(page)
	var cmd tea.Cmd
	m.currentModel, cmd = m.currentModel.Update(pager.EnteredMsg{})
	m.viewCache[m.state] = m.currentModel
	return *m, cmd
}

// startExport swaps the pause menu for a "Exporting…" notice and renders the
// sheet in the background. The Markdown is built now, so later edits to the
// character can't race with the export.
func (m model) startExport() (tea.Model, tea.Cmd) {
	c := m.config.Character
	md, title := sheet.Markdown(c), sheet.Title(c)
	path, err := pdfexport.OutputPath(m.config.ExportDir, c.Name)
	if err != nil {
		return m, func() tea.Msg { return exportDoneMsg{err: err} }
	}

	m.modal = dialog.Busy("Exporting…", "Creating "+filepath.Base(path))
	if m.termWidth > 0 {
		m.modal, _ = m.modal.Update(m.bodySize())
	}

	exporter := m.config.Exporter
	return m, func() tea.Msg {
		written, err := exporter.Export(md, path, title)
		return exportDoneMsg{path: written, err: err}
	}
}

// exportResult opens a notice saying where the PDF went, or why it failed.
func exportResult(msg exportDoneMsg) tea.Cmd {
	opts := dialog.NoticeOptions{Title: "Exported", Width: 56}
	switch {
	case msg.err == nil:
		opts.Body = "Your character sheet was saved to:\n\n" + msg.path
	case errors.Is(msg.err, pdfexport.ErrUnavailable):
		opts.Title = "PDF service not running"
		opts.Body = "Couldn't reach the PDF service, so nothing was exported. " +
			"Start it from the pdf-out folder with:\n\n" +
			".venv/bin/python server.py --bind 'tcp://*:5556'\n\n" +
			"Then choose Export PDF again.\n\n(" + msg.err.Error() + ")"
	default:
		opts.Title = "Export failed"
		opts.Body = msg.err.Error()
	}
	return dialog.Notice(opts)
}
