// Package sheet renders a character as a Markdown character sheet.
package sheet

import (
	"fmt"
	"strings"

	"dndwiz/character"
	"dndwiz/character/ability"
	"dndwiz/character/alignment"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/score"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
	elven "dndwiz/character/species/elven_lineage"
)

// Markdown returns the character sheet as Markdown. Sections the player hasn't
// filled in yet are left out.
func Markdown(c *character.Character) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	w("# %s\n\n", Escape(name(c)))
	if t := Tagline(c); t != "" {
		w("*%s*\n\n", Escape(t))
	}

	writeAbilityScores(w, c)
	writeClass(w, c)
	writeSpecies(w, c)
	writeBackground(w, c)

	if c.Alignment != alignment.None {
		a := alignment.Get(c.Alignment)
		w("## Alignment\n\n**%s**\n\n%s\n\n", a.Name, a.Desc)
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}

// Title is the PDF document title.
func Title(c *character.Character) string {
	return name(c) + " - Character Sheet"
}

func name(c *character.Character) string {
	if n := strings.TrimSpace(c.Name); n != "" {
		return n
	}
	return "Unnamed Adventurer"
}

// Tagline sums the character up, e.g. "Sage • Gold Dragonborn Wizard".
func Tagline(c *character.Character) string {
	var parts []string
	if c.Background != background.None {
		parts = append(parts, background.Get(c.Background).Name)
	}
	var identity []string
	if s := speciesName(c); s != "" {
		identity = append(identity, s)
	}
	if c.Class != class.None {
		identity = append(identity, class.Get(c.Class).Name)
	}
	if len(identity) > 0 {
		parts = append(parts, strings.Join(identity, " "))
	}
	return strings.Join(parts, " • ")
}

func speciesName(c *character.Character) string {
	switch {
	case c.Species == species.None:
		return ""
	case c.Species == species.Dragonborn && c.DraconicAncestry != draconic.None:
		return draconic.Get(c.DraconicAncestry).Name + " " + species.Get(c.Species).Name
	case c.Species == species.Elf && c.ElvenLineage != elven.None:
		return elven.Get(c.ElvenLineage).Name
	}
	return species.Get(c.Species).Name
}

type writer func(format string, args ...any)

func writeAbilityScores(w writer, c *character.Character) {
	if c.AbilityScore == (score.Ability{}) {
		return
	}
	w("## Ability Scores\n\n")
	w("| Ability | Score | Modifier |\n|---|:---:|:---:|\n")
	for i, a := range ability.GetAll() {
		s := c.AbilityScore[i]
		val, mod := "-", "-"
		if s > 0 {
			val, mod = fmt.Sprint(s), score.ModifierString(s)
		}
		label := a.Name + " (" + a.Abbr + ")"
		if c.HasPrimaryAbility(ability.Ability(i + 1)) {
			label = "**" + label + "**"
		}
		w("| %s | %s | %s |\n", label, val, mod)
	}
	w("\n")
	if c.AbilityScoreMethod != score.None {
		w("Method: %s", c.AbilityScoreMethod)
		if len(c.PrimaryAbilities) > 0 {
			w(". Primary abilities are in bold")
		}
		w(".\n\n")
	}
}

func writeClass(w writer, c *character.Character) {
	if c.Class == class.None {
		return
	}
	cls := class.Get(c.Class)
	w("## Class: %s\n\n%s\n\n", cls.Name, cls.Desc)
	if len(c.PrimaryAbilities) > 0 {
		w("- **Primary Ability:** %s\n", names(c.PrimaryAbilities))
	}
	w("- **Hit Point Die:** %s\n", class.GetHitPointDieString(c.Class))
	w("- **Saving Throws:** %s\n", cls.SavingThrow)
	w("- **Skill Proficiencies:** %s\n", skillChoices(cls.SkillProficiency))
	w("- **Weapon Proficiencies:** %s\n", cls.WeaponProficiencies)
	w("- **Armor Training:** %s\n", cls.ArmorTraining)
	w("- **Starting Equipment:** %s\n\n", cls.StartingEquipment)
}

func skillChoices(sp class.SkillProficiency) string {
	var s []string
	for _, sk := range sp.From {
		s = append(s, skill.Get(sk).Name)
	}
	return fmt.Sprintf("choose %d from %s", sp.Has, strings.Join(s, ", "))
}

func writeSpecies(w writer, c *character.Character) {
	if c.Species == species.None {
		return
	}
	sp := species.Get(c.Species)
	w("## Species: %s\n\n%s\n\n", speciesName(c), sp.Desc)
	w("- **Creature Type:** %s\n", sp.CreatureType)
	if c.Size != "" {
		w("- **Size:** %s\n", c.Size)
	}
	w("- **Speed:** %s\n", sp.Speed)
	w("- **Traits:** %s\n", sp.Traits)
	if c.Species == species.Dragonborn && c.DraconicAncestry != draconic.None {
		d := draconic.Get(c.DraconicAncestry)
		w("- **Draconic Ancestry:** %s (%s damage)\n", d.Name, d.DamageType)
	}
	if c.Species == species.Elf && c.ElvenLineage != elven.None {
		l := elven.Get(c.ElvenLineage)
		w("- **Elven Lineage:** %s. %s\n", l.Name, l.Lvl1)
	}
	w("\n")
}

func writeBackground(w writer, c *character.Character) {
	if c.Background == background.None {
		return
	}
	bg := background.Get(c.Background)
	w("## Background: %s\n\n%s\n\n", bg.Name, bg.Desc)
	w("- **Ability Scores:** %s\n", names(ability.Abilities(bg.Abilities[:])))
	w("- **Skill Proficiencies:** %s\n", background.GetSkills(c.Background))
	w("- **Feat:** %s\n", bg.Feat)
	w("- **Tool Proficiency:** %s\n", bg.Tool)
	w("- **Equipment:** %s\n\n", background.EquipmentOptions(c.Background))
}

func names(as ability.Abilities) string {
	var s []string
	for _, a := range as {
		s = append(s, ability.Get(a).Name)
	}
	return strings.Join(s, ", ")
}

var mdEscaper = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "{", `\{`, "}", `\}`,
	"[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "#", `\#`, "|", `\|`,
	"!", `\!`, "~", `\~`,
)

// Escape makes player-typed text print literally in Markdown.
func Escape(s string) string {
	s = strings.Join(strings.Fields(s), " ") // no newlines or runs of spaces
	return mdEscaper.Replace(s)
}
