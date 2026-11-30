// Package pages/skills.go: choosing class skill proficiencies.
package pages

import (
	"fmt"

	"dndwiz/character"
	"dndwiz/character/ability"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/score"
	"dndwiz/character/skill"
	"dndwiz/tui/pager"
	"dndwiz/tui/style"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// proficiencyBonus is a level 1 character's bonus for skills they're
// proficient in.
const proficiencyBonus = 2

// skillsModel lets the player choose the class's skill proficiencies. Choices
// go straight onto the character, so leaving with Esc keeps them.
type skillsModel struct {
	c             *character.Character
	cursor        int // 0..len(options); len(options) is the Done button
	width, height int
	note          string // why the last toggle didn't work
}

func NewSkillsModel(c *character.Character) tea.Model { return skillsModel{c: c} }

func (m skillsModel) Init() tea.Cmd { return nil }

func (m skillsModel) options() []skill.Skill {
	if m.c.Class == class.None {
		return nil
	}
	return class.Get(m.c.Class).SkillProficiency.From
}

func (m skillsModel) onDone() bool { return m.cursor == len(m.options()) }

func (m skillsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case pager.EnteredMsg:
		// The class may have changed since this screen was last open.
		m.cursor = min(m.cursor, len(m.options()))
		m.note = ""
	case tea.KeyMsg:
		m.note = ""
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.options()) {
				m.cursor++
			}
		case "enter", " ":
			if m.onDone() {
				if m.c.SkillsToChoose() == 0 {
					return m, pager.SwitchTo(pager.Charsheet)
				}
				m.note = fmt.Sprintf("Choose %d more first.", m.c.SkillsToChoose())
				return m, nil
			}
			m.toggle(m.options()[m.cursor])
		}
	}
	return m, nil
}

func (m *skillsModel) toggle(s skill.Skill) {
	switch {
	case m.c.HasBackgroundSkill(s):
		m.note = skill.Get(s).Name + " already comes from your background."
	case !m.c.ToggleClassSkill(s):
		m.note = "You've chosen all your skills. Unselect one to pick another."
	case m.c.SkillsToChoose() == 0:
		m.cursor = len(m.options()) // jump to Done
	}
}

// --- View ---

func (m skillsModel) View() string {
	center := func(s string) string {
		return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(s)
	}
	if m.c.Class == class.None {
		return lipgloss.JoinVertical(lipgloss.Center,
			center(style.Title.Render("Skills")), "",
			center(style.Desc.Render("Choose a class first: it decides which skills you can pick.")))
	}

	cls := class.Get(m.c.Class)
	has := cls.SkillProficiency.Has
	title := center(style.Title.Render(fmt.Sprintf("Choose %d %s Skills", has, cls.Name)))
	count := center(style.Label.Render(fmt.Sprintf("%d of %d chosen", len(m.c.ClassSkills), has)))

	var rows []string
	for i, s := range m.options() {
		rows = append(rows, m.row(i, s))
	}
	done := "  Done  "
	switch {
	case m.onDone() && m.c.SkillsToChoose() == 0:
		done = style.Label.Render("[ Done ]")
	case m.onDone():
		done = style.Desc.Render("[ Done ]")
	case m.c.SkillsToChoose() > 0:
		done = style.Desc.Render(done)
	}
	rows = append(rows, "", done)
	list := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).Padding(0, 1).
		Render(lipgloss.JoinVertical(lipgloss.Left, rows...))

	detail := ""
	if !m.onDone() {
		s := m.options()[m.cursor]
		a := ability.Get(ability.ForSkill(s))
		detail = style.TypesetBody(fmt.Sprintf("%s (%s): %s", skill.Get(s).Name, a.Name, skill.Get(s).Desc), min(max(m.width-8, 30), 64))
	}
	note := ""
	if m.note != "" {
		note = style.Desc.Render(m.note)
	}

	bgNote := ""
	if m.c.Background != background.None {
		bgNote = style.Desc.Render("Marked BG: already yours from the " + background.Get(m.c.Background).Name + " background.")
	}

	return lipgloss.JoinVertical(lipgloss.Center,
		title, count, "", center(list), "", center(detail), center(note), center(bgNote))
}

func (m skillsModel) row(i int, s skill.Skill) string {
	box := "[ ]"
	switch {
	case m.c.HasBackgroundSkill(s):
		box = "[BG]"
	case m.c.HasClassSkill(s):
		box = "[x]"
	}
	a := ability.ForSkill(s)
	line := fmt.Sprintf("%-4s %-16s %s %s", box, skill.Get(s).Name, ability.Get(a).Abbr, bonusFor(m.c, s))
	switch {
	case i == m.cursor:
		return style.Label.Render("> " + line)
	case m.c.HasBackgroundSkill(s):
		return style.Desc.Render("  " + line)
	}
	return "  " + line
}

// bonusFor is the skill's bonus: the ability modifier, plus the proficiency
// bonus if the character is proficient. Empty until the ability is scored.
func bonusFor(c *character.Character, s skill.Skill) string {
	a := ability.ForSkill(s)
	if a == ability.None {
		return ""
	}
	mod, err := score.Modifier(c.AbilityScore[a-1])
	if err != nil {
		return ""
	}
	if c.HasClassSkill(s) || c.HasBackgroundSkill(s) {
		mod += proficiencyBonus
	}
	return fmt.Sprintf("%+d", mod)
}

func (m skillsModel) Help() []style.Hint {
	if m.c.Class == class.None {
		return []style.Hint{{Key: "esc", Desc: "back"}}
	}
	enter := "choose/unchoose"
	if m.onDone() {
		enter = "done"
	}
	return []style.Hint{
		{Key: "↑/↓", Desc: "move"}, {Key: "enter", Desc: enter},
		{Key: "esc", Desc: "back"}, {Key: "?", Desc: "help"},
	}
}

func (m skillsModel) HelpPage() (string, func(int) string, bool) {
	return "Skills Help", func(w int) string {
		p := func(s string) string { return style.TypesetBody(s, w) }
		var list []string
		for _, s := range skill.All {
			a := ability.Get(ability.ForSkill(s)).Abbr
			list = append(list, style.Label.Render(skill.Get(s).Name+" ("+a+")"), p(skill.Get(s).Desc), "")
		}
		return lipgloss.JoinVertical(lipgloss.Left,
			style.Header.Render("What are skills?"),
			p("Skills are things your character is trained in, like sneaking, persuading, or "+
				"knowing history. When you try something that uses a skill you're proficient in, "+
				"you add your Proficiency Bonus (+2 at level 1) to the roll."),
			"",
			p("Your background gives you two skills. Your class lets you choose more from its "+
				"own list. A skill your background already gives is marked BG and can't be "+
				"chosen again, so pick a different one."),
			style.TypesetDivider(w),
			style.Header.Render("How to use this screen"),
			p("Move up and down and press Enter or Space to choose or unchoose a skill. When "+
				"you've chosen enough, move to Done and press Enter. Your choices are saved as "+
				"you go, and you can come back at any time."),
			"",
			p("The number next to each skill is its bonus: the ability's modifier, plus +2 if "+
				"you're proficient. It appears once you've set your ability scores."),
			style.TypesetDivider(w),
			style.Header.Render("Not sure what to pick?"),
			p("Pick skills that use your best abilities, and ones that fit who your character is. "+
				"Perception is useful to almost everyone. "+
				"Stealth suits sneaky characters, and Persuasion suits talkers."),
			style.TypesetDivider(w),
			style.Header.Render("All skills"),
			lipgloss.JoinVertical(lipgloss.Left, list...),
			style.Desc.Render("Press Esc or ? to close."),
		)
	}, true
}
