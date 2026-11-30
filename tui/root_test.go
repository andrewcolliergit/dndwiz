package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"dndwiz/character"
	"dndwiz/character/class"
	"dndwiz/pdfexport"
	"dndwiz/tui/pager"

	tea "github.com/charmbracelet/bubbletea"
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

type fakeExporter struct {
	md, path, title string
	err             error
}

func (f *fakeExporter) Export(md, path, title string) (string, error) {
	f.md, f.path, f.title = md, path, title
	return path, f.err
}

// exportFlow runs Export PDF from the pause menu and returns the notice shown.
func exportFlow(t *testing.T, ex *fakeExporter) (model, string) {
	t.Helper()
	c := character.NewCharacter()
	c.Name = "Vex"
	cfg := Config{Character: &c, Exporter: ex, ExportDir: t.TempDir()}
	m := model{config: &cfg, termWidth: 100, termHeight: 40}
	m.initView(pager.Charsheet)

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // pause menu
	next, _ = next.Update(cmd())
	for range 2 { // Resume -> Save -> Export PDF
		next, _ = next.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	next, cmd = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	next, cmd = next.Update(cmd()) // exportStartMsg: busy modal, export runs
	if !strings.Contains(next.(model).modal.View(), "Exporting") {
		t.Fatal("no Exporting… notice")
	}
	next, cmd = next.Update(cmd()) // exportDoneMsg
	next, _ = next.Update(cmd())   // the result notice opens
	nm := next.(model)
	return nm, nm.modal.View()
}

func TestExportPDF(t *testing.T) {
	ex := &fakeExporter{}
	_, view := exportFlow(t, ex)

	if !strings.HasPrefix(ex.md, "# Vex\n") || ex.title != "Vex - Character Sheet" {
		t.Fatalf("exported %q / %q", ex.md, ex.title)
	}
	if !filepath.IsAbs(ex.path) || filepath.Base(ex.path) != "Vex.pdf" {
		t.Fatalf("path = %q", ex.path)
	}
	if !strings.Contains(view, "Exported") || !strings.Contains(view, "Vex.pdf") {
		t.Fatalf("notice = %s", view)
	}
}

func TestExportPDFServiceDown(t *testing.T) {
	ex := &fakeExporter{err: fmt.Errorf("%w: refused", pdfexport.ErrUnavailable)}
	_, view := exportFlow(t, ex)
	if !strings.Contains(view, "PDF service not running") || !strings.Contains(view, "5556") {
		t.Fatalf("notice = %s", view)
	}
}
