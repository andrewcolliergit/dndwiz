package pages

import (
	"errors"
	"strings"

	"dndwiz/dndapi"
	"dndwiz/tui/style"

	"github.com/charmbracelet/lipgloss"
)

// API is a cache-only view of the dnd-api library, set by the root at start.
// It never waits: a record that hasn't arrived yet is queued and the screen
// shows local data until the root redraws it. nil means no service is
// configured, so screens use local data only.
var API *dndapi.Library

// rulesText renders API entries (traits, features) as a titled list of name
// and description. It returns "" when there is nothing to show.
func rulesText(header string, entries []rulesEntry, width int) string {
	if len(entries) == 0 {
		return ""
	}
	rows := []string{style.Header.Render(header)}
	for _, e := range entries {
		if e.name != "" {
			rows = append(rows, style.Label.Render(e.name))
		}
		rows = append(rows, style.Body.Width(width).Render(plain(e.desc)), "")
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

type rulesEntry struct{ name, desc string }

func traitEntries(ts []dndapi.Trait) []rulesEntry {
	out := make([]rulesEntry, len(ts))
	for i, t := range ts {
		out[i] = rulesEntry{t.Name, t.Description}
	}
	return out
}

func featureEntries(fs []dndapi.Feature) []rulesEntry {
	out := make([]rulesEntry, len(fs))
	for i, f := range fs {
		out[i] = rulesEntry{f.Name, f.Description}
	}
	return out
}

// plain strips the API's Markdown bold markers for the terminal.
func plain(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "**", "")
}

// loadingNote is shown while rules text for the item is still on its way.
func loadingNote(err error) string {
	if API == nil || err == nil {
		return ""
	}
	if errors.Is(err, dndapi.ErrNotLoaded) {
		return style.Desc.Render("Loading full rules text…")
	}
	return ""
}
