// Package pages/subspecies.go: the Gnomish Lineage, Giant Ancestry, and
// Fiendish Legacy choice. One screen serves all three; its options and title
// follow the character's species.
package pages

import (
	"dndwiz/character"
	"dndwiz/character/species/subspecies"
	"dndwiz/dndapi"
	"dndwiz/tui/pager"
	"dndwiz/tui/shell"
	"dndwiz/tui/style"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var SubspeciesConfig = shell.ShellConfig[subspecies.Subspecies]{
	ContentTitle: "Species Option",
	MenuTitle:    "Choose an Option",
	MenuTitleFunc: func(c *character.Character) string {
		if g, ok := subspecies.For(c.Species); ok {
			return "Choose " + g.Name
		}
		return "Choose an Option"
	},
	Layout:   shell.LayoutSidebar,
	ShowDesc: false,
	HelpContent: func(w int) string {
		p := func(s string) string { return style.TypesetBody(s, w) }
		term := func(name, text string) string {
			return lipgloss.JoinVertical(lipgloss.Left, style.Label.Render(name), p(text), "")
		}
		return lipgloss.JoinVertical(lipgloss.Left,
			style.Header.Render("What is this choice?"),
			p("Some species come in several kinds, and you pick which one your character is. "+
				"It adds a benefit on top of everything the species already gives you. Gnomes "+
				"choose a lineage, Goliaths a giant ancestry, and Tieflings a fiendish legacy."),
			"",
			p("Move the cursor to read about each option, and press Enter or Space to choose. "+
				"You can come back and change it at any time."),
			style.TypesetDivider(w),

			style.Header.Render("The choices"),
			term("Gnomish Lineage",
				"Forest Gnomes use illusion and can talk to animals. Rock Gnomes are tinkerers who "+
					"can build small clockwork toys."),
			term("Giant Ancestry",
				"Each giant gives a different boon you can use a few times per Long Rest: "+
					"teleporting (Cloud), extra fire or cold damage (Fire, Frost), knocking foes "+
					"down (Hill), shrugging off damage (Stone), or striking back with thunder (Storm)."),
			term("Fiendish Legacy",
				"Each legacy gives a damage resistance and a cantrip now, and a new spell at "+
					"levels 3 and 5. Abyssal is poison, Chthonic is necrotic, and Infernal is fire."),
			style.TypesetDivider(w),

			style.Header.Render("Words you will see"),
			term("Proficiency Bonus",
				"A bonus that grows with your level. It's +2 at level 1, so most of these boons "+
					"can be used twice before a Long Rest."),
			term("Cantrip", "A simple spell you can cast as often as you like."),
			term("Resistance", "You take half damage of that type."),
			term("Reaction",
				"A quick response you can make once per round, even on someone else's turn."),
			style.TypesetDivider(w),

			style.Header.Render("Not sure what to pick?"),
			p("Pick what sounds fun to use. For a Goliath fighter, Stone's Endurance keeps you "+
				"standing and Fire's Burn hits harder. A spellcasting Tiefling may like Infernal's "+
				"Fire Bolt, which is one of the strongest cantrips."),
			"",
			style.Desc.Render("Press Esc or ? to close."),
		)
	},
	GetItems: func(c *character.Character) []shell.MenuItem {
		g, ok := subspecies.For(c.Species)
		if !ok {
			return nil
		}
		items := make([]shell.MenuItem, 0, len(g.Options))
		for _, o := range g.Options {
			items = append(items, shell.MenuItem{Label: subspecies.Get(o).Name, Data: o})
		}
		return items
	},
	OnSelect: func(c *character.Character, s subspecies.Subspecies) tea.Cmd {
		c.Subspecies = s
		return pager.SwitchTo(pager.Charsheet)
	},
	Content: func(c *character.Character, s subspecies.Subspecies, w int) string {
		info := subspecies.Get(s)
		rows := []string{
			style.Title.Render(info.Name),
			style.Desc.Width(w).Render(info.Desc),
			style.TypesetDivider(w - 2),
			style.Label.Render("Level 1: ") + info.Benefit,
		}
		if info.Lvl3 != "" {
			rows = append(rows,
				style.Label.Render("Level 3: ")+info.Lvl3,
				style.Label.Render("Level 5: ")+info.Lvl5)
		}
		if g, ok := subspecies.GroupOf(s); ok {
			rows = append(rows, "", style.Desc.Width(w).Render(g.Desc))
		}
		if API != nil {
			if ts, err := API.SubspeciesTraits(dndapi.SubspeciesIndex(s)); err == nil {
				rows = append(rows, "", rulesText("Full Rules", traitEntries(ts), w))
			} else if note := loadingNote(err); note != "" {
				rows = append(rows, "", note)
			}
		}
		return lipgloss.JoinVertical(lipgloss.Left, rows...)
	},
}
