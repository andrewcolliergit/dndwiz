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
	"dndwiz/character/species/subspecies"
	"dndwiz/dndapi"
)

// Details is optional rules text from the D&D API. Empty fields are skipped,
// so a sheet without them still has everything from the local model.
type Details struct {
	SpeciesTraits    []dndapi.Trait
	SubspeciesTraits []dndapi.Trait
	ClassFeatures    []dndapi.Feature // level 1
	Feat             *dndapi.Feat     // the background's feat
	Exported         string           // the export date, e.g. "November 30, 2026"
}

// Gather looks up the Details for c. Lookups that fail are left empty; lib
// may be nil.
func Gather(lib *dndapi.Library, c *character.Character) Details {
	var d Details
	if lib == nil {
		return d
	}
	if c.Species != species.None {
		d.SpeciesTraits, _ = lib.SpeciesTraits(c.Species)
	}
	if idx := subspeciesIndex(c); idx != "" {
		d.SubspeciesTraits, _ = lib.SubspeciesTraits(idx)
	}
	if c.Class != class.None {
		d.ClassFeatures, _ = lib.ClassFeatures(c.Class, 1)
	}
	if c.Background != background.None {
		if f, err := lib.Feat(background.Get(c.Background).Feat); err == nil {
			d.Feat = &f
		}
	}
	return d
}

func subspeciesIndex(c *character.Character) string {
	switch c.Species {
	case species.Dragonborn:
		return dndapi.AncestryIndex(c.DraconicAncestry)
	case species.Elf:
		return dndapi.LineageIndex(c.ElvenLineage)
	}
	return dndapi.SubspeciesIndex(c.Subspecies)
}

// Markdown returns the character sheet as Markdown from the local model only.
func Markdown(c *character.Character) string { return MarkdownWith(c, Details{}) }

// MarkdownWith returns the character sheet as Markdown, adding the rules text
// in d. Sections the player hasn't filled in yet are left out.
func MarkdownWith(c *character.Character, d Details) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	w("# %s\n\n", Escape(name(c)))
	if t := Tagline(c); t != "" {
		w("*%s*\n\n", Escape(t))
	}
	if d.Exported != "" {
		w("Exported %s\n\n", Escape(d.Exported))
	}

	writeAbilityScores(w, c)
	writeClass(w, c)
	writeRules(w, "Level 1 Features", featureRules(d.ClassFeatures))
	writeSpecies(w, c)
	writeRules(w, "Species Traits", traitRules(d.SpeciesTraits))
	writeRules(w, subspeciesHeading(c), traitRules(d.SubspeciesTraits))
	writeBackground(w, c)
	if d.Feat != nil {
		writeRules(w, "Feat: "+d.Feat.Name, []rule{{"", d.Feat.Description}})
	}
	writeSkills(w, c)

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
	case c.Subspecies != subspecies.None:
		return subspecies.Get(c.Subspecies).Tagline // e.g. "Rock Gnome"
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
	if g, ok := subspecies.For(c.Species); ok && c.Subspecies != subspecies.None {
		o := subspecies.Get(c.Subspecies)
		w("- **%s:** %s. %s", g.Name, o.Name, o.Benefit)
		if o.Lvl3 != "" {
			w(" Level 3: %s. Level 5: %s.", o.Lvl3, o.Lvl5)
		}
		w("\n")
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

type rule struct{ name, desc string }

func traitRules(ts []dndapi.Trait) []rule {
	out := make([]rule, len(ts))
	for i, t := range ts {
		out[i] = rule{t.Name, t.Description}
	}
	return out
}

func featureRules(fs []dndapi.Feature) []rule {
	out := make([]rule, len(fs))
	for i, f := range fs {
		out[i] = rule{f.Name, f.Description}
	}
	return out
}

func subspeciesHeading(c *character.Character) string {
	switch {
	case c.Species == species.Elf:
		return "Lineage Traits"
	case c.Species == species.Dragonborn:
		return "Ancestry Traits"
	}
	if g, ok := subspecies.For(c.Species); ok {
		return g.Name + " Traits" // e.g. "Giant Ancestry Traits"
	}
	return "Traits"
}

// writeRules adds API rules text as a subsection. The API's text is already
// Markdown; its single newlines separate paragraphs, so they become blank
// lines.
func writeRules(w writer, heading string, rules []rule) {
	if len(rules) == 0 {
		return
	}
	w("### %s\n\n", heading)
	for _, r := range rules {
		body := paragraphs(r.desc)
		if r.name != "" {
			body = "**" + r.name + ".** " + body
		}
		w("%s\n\n", body)
	}
}

func paragraphs(s string) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	// The API writes small tables as "A / B" lines, e.g. the Draconic
	// Ancestors table. Turn a run of two or more into a Markdown table.
	var out []string
	for i := 0; i < len(lines); {
		j := i
		for j < len(lines) && strings.Contains(lines[j], " / ") {
			j++
		}
		if j-i < 2 {
			out = append(out, lines[i])
			i++
			continue
		}
		out = append(out, slashTable(lines[i:j]))
		i = j
	}
	return strings.Join(out, "\n\n")
}

// slashTable renders "Dragon / Damage Type", "Black / Acid", ... as a table
// whose first line is the header.
func slashTable(rows []string) string {
	cells := func(row string) []string {
		parts := strings.Split(row, " / ")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts
	}
	header := cells(rows[0])
	var b strings.Builder
	b.WriteString("| " + strings.Join(header, " | ") + " |\n")
	b.WriteString("|" + strings.Repeat("---|", len(header)) + "\n")
	for _, row := range rows[1:] {
		c := cells(row)
		for len(c) < len(header) {
			c = append(c, "")
		}
		b.WriteString("| " + strings.Join(c[:len(header)], " | ") + " |\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// proficiencyBonus is a level 1 character's bonus for proficient skills.
const proficiencyBonus = 2

func writeSkills(w writer, c *character.Character) {
	skills := c.SkillProficiencies()
	if len(skills) == 0 && c.Class == class.None {
		return
	}
	w("## Skill Proficiencies\n\n")
	if len(skills) > 0 {
		w("| Skill | Ability | Bonus | From |\n|---|:---:|:---:|---|\n")
		for _, s := range skills {
			a := ability.ForSkill(s)
			bonus := "-"
			if a != ability.None {
				if mod, err := score.Modifier(c.AbilityScore[a-1]); err == nil {
					bonus = fmt.Sprintf("%+d", mod+proficiencyBonus)
				}
			}
			from := "Class"
			if c.HasBackgroundSkill(s) {
				from = "Background"
			}
			w("| %s | %s | %s | %s |\n", skill.Get(s).Name, ability.Get(a).Abbr, bonus, from)
		}
		w("\n")
	}
	if n := c.SkillsToChoose(); n > 0 {
		w("%d more class skill%s still to choose.\n\n", n, map[bool]string{true: "s", false: ""}[n > 1])
	}
}
