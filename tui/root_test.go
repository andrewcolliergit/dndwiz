package tui

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dndwiz/character"
	"dndwiz/character/class"
	"dndwiz/dndapi"
	"dndwiz/pdfexport"
	"dndwiz/timestamp"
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
	fixed := func() time.Time { return time.Date(2026, 11, 30, 14, 5, 0, 0, time.Local) }
	cfg := Config{Character: &c, Exporter: ex, ExportDir: t.TempDir(), Clock: timestamp.Local{Now: fixed}}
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
	if !strings.Contains(ex.md, "Exported November 30, 2026") {
		t.Fatalf("no export date on the sheet:\n%s", ex.md)
	}
	if !filepath.IsAbs(ex.path) || filepath.Base(ex.path) != "Vex_11_30_2026.pdf" {
		t.Fatalf("path = %q", ex.path)
	}
	if !strings.Contains(view, "Exported") || !strings.Contains(view, "Vex_11_30_2026.pdf") {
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

type slowGetter struct{ data map[string]string }

func (g slowGetter) Get(q dndapi.Query) (json.RawMessage, error) {
	if d, ok := g.data[q.String()]; ok {
		return json.RawMessage(d), nil
	}
	return nil, fmt.Errorf("%w: %s", dndapi.ErrNotFound, q)
}

type downGetter struct{}

func (downGetter) Get(q dndapi.Query) (json.RawMessage, error) {
	return nil, fmt.Errorf("%w: refused", dndapi.ErrUnavailable)
}

func TestBackgroundFetchRunsToCompletion(t *testing.T) {
	c := character.NewCharacter()
	lib := dndapi.NewLibrary(slowGetter{map[string]string{}})
	cfg := Config{Character: &c, Library: lib}
	m := model{config: &cfg, fetching: true}
	m.initView(pager.Title)
	lib.QueueAll()

	cmd := m.Init()
	var next tea.Model = m
	for steps := 0; cmd != nil; steps++ {
		if steps > 500 {
			t.Fatal("fetch loop never ended")
		}
		next, cmd = next.Update(cmd())
	}
	if next.(model).fetching || lib.Pending() {
		t.Fatal("fetch did not finish")
	}
}

func TestBackgroundFetchWaitsWhenServiceIsDown(t *testing.T) {
	c := character.NewCharacter()
	lib := dndapi.NewLibrary(downGetter{})
	cfg := Config{Character: &c, Library: lib}
	m := model{config: &cfg, fetching: true}
	m.initView(pager.Title)
	lib.QueueAll()

	next, cmd := m.Update(m.Init()())
	if !next.(model).fetching || cmd == nil {
		t.Fatal("expected a retry to be scheduled")
	}
	// A key press while waiting must not start a second fetch loop.
	_, cmd2 := next.Update(tea.KeyMsg{Type: tea.KeyDown})
	if cmd2 != nil {
		if _, isStep := cmd2().(apiStepMsg); isStep {
			t.Fatal("started a second fetch during the cooldown")
		}
	}
}
