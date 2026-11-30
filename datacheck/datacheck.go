// Package datacheck compares dndwiz's local rules data with the D&D API and
// lists every difference, so mistakes in the local tables get caught.
package datacheck

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"dndwiz/character/ability"
	"dndwiz/character/alignment"
	"dndwiz/character/background"
	"dndwiz/character/class"
	"dndwiz/character/skill"
	"dndwiz/character/species"
	draconic "dndwiz/character/species/draconic_ancestry"
	"dndwiz/character/species/subspecies"
	"dndwiz/dndapi"
)

// Mismatch is one field where the local data and the API disagree.
type Mismatch struct {
	Item  string // e.g. "class wizard"
	Field string // e.g. "hit die"
	Local string
	API   string
	// Expected explains a difference that is intended. Empty means it's
	// probably a mistake in the local data.
	Expected string
}

func (m Mismatch) String() string {
	s := fmt.Sprintf("%s: %s\n    local: %s\n    API:   %s", m.Item, m.Field, m.Local, m.API)
	if m.Expected != "" {
		s += "\n    expected: " + m.Expected
	}
	return s
}

// expected lists differences that are on purpose, keyed by "item: field".
// The check still reports them, but they don't count as failures.
var expected = map[string]string{
	"class monk: weapon proficiencies":  "the local data states the rule (Martial weapons that have the Light property); the API lists those weapons by name",
	"class rogue: weapon proficiencies": "the local data states the rule (Martial weapons with Finesse or Light); the API lists those weapons by name",
	"class warlock: starting equipment": "the local data follows the Player's Handbook, Book (occult lore); the API just says Book",
}

// Unexpected returns the mismatches that aren't marked as expected.
func Unexpected(ms []Mismatch) []Mismatch {
	var out []Mismatch
	for _, m := range ms {
		if m.Expected == "" {
			out = append(out, m)
		}
	}
	return out
}

// Check compares every local table with the API. It returns an error only
// when a record can't be fetched at all (for example, the service is down).
func Check(lib *dndapi.Library) ([]Mismatch, error) {
	c := &checker{lib: lib}
	for _, step := range []func() error{
		c.classes, c.species, c.ancestries, c.subspecies, c.backgrounds, c.skills, c.alignments,
	} {
		if err := step(); err != nil {
			return c.out, err
		}
	}
	return c.out, nil
}

type checker struct {
	lib *dndapi.Library
	out []Mismatch
}

func (c *checker) diff(item, field, local, api string) {
	if local != api {
		c.out = append(c.out, Mismatch{item, field, local, api, expected[item+": "+field]})
	}
}

// --- Classes ---

func (c *checker) classes() error {
	for i, info := range class.GetAll() {
		cl := class.Class(i + 1)
		r, err := c.lib.Class(cl)
		if err != nil {
			return err
		}
		item := "class " + r.Index

		c.diff(item, "hit die", fmt.Sprint(info.HitPointDie.Sides()), fmt.Sprint(r.HitDie))
		primary := r.PrimaryAbility.AbilityScores
		if pa := r.PrimaryAbility.Options; pa != nil {
			primary = append(primary, pa.Items()...)
		}
		c.diff(item, "primary ability", abilitySet(info.PrimaryAbility.From), refSet(primary, ""))
		c.diff(item, "saving throws", abilitySet(ability.Abilities(info.SavingThrow)), refSet(r.SavingThrows, ""))

		if len(r.ProficiencyChoices) > 0 {
			pc := r.ProficiencyChoices[0]
			c.diff(item, "skill choices: how many", fmt.Sprint(info.SkillProficiency.Has), fmt.Sprint(pc.Choose))
			c.diff(item, "skill choices", skillSet(info.SkillProficiency.From), refSet(pc.Items(), "skill-"))
		}

		var apiArmor, apiWeapons []string
		for _, p := range r.Proficiencies {
			switch n := strings.ToLower(p.Name); {
			case strings.Contains(n, "armor"), n == "shields":
				apiArmor = append(apiArmor, n)
			case strings.HasSuffix(n, "weapons"):
				apiWeapons = append(apiWeapons, n)
			}
		}
		c.diff(item, "armor training", armorKeywords(info.ArmorTraining), armorKeywords(strings.Join(apiArmor, ", ")))
		c.diff(item, "weapon proficiencies", weaponKeywords(info.WeaponProficiencies), weaponKeywords(strings.Join(apiWeapons, ", ")))

		if len(r.StartingEquipment) > 0 {
			c.diff(item, "starting equipment",
				normalizeOptions(info.StartingEquipment),
				normalizeOptions(splitOptions(r.StartingEquipment[0].Desc)))
		}
	}
	return nil
}

// --- Species ---

func (c *checker) species() error {
	for i, info := range species.GetAll() {
		s := species.Species(i + 1)
		r, err := c.lib.Species(s)
		if err != nil {
			return err
		}
		item := "species " + r.Index

		c.diff(item, "creature type", info.CreatureType, r.Type)
		c.diff(item, "speed", fmt.Sprint(int(info.Speed)), fmt.Sprint(r.Speed))

		var local []string
		for _, sz := range info.Size {
			local = append(local, strings.Fields(sz)[0]) // "Medium (about ...)" -> "Medium"
		}
		c.diff(item, "sizes", sortedSet(local), sortedSet(r.Sizes()))

		var apiTraits []string
		for _, t := range r.Traits {
			apiTraits = append(apiTraits, traitName(t.Name))
		}
		// The Player's Handbook lists Dragonborn's Breath Weapon and Damage
		// Resistance as species traits; the API puts them on each ancestry
		// ("Breath Weapon: Fire"). Other subspecies traits, such as a
		// Tiefling's legacy resistance, are part of a trait already listed.
		if s == species.Dragonborn && len(r.Subspecies) > 0 {
			sub, err := c.lib.Subspecies(r.Subspecies[0].Index)
			if err != nil {
				return err
			}
			for _, t := range sub.Traits {
				name, _, _ := strings.Cut(t.Name, ":")
				apiTraits = append(apiTraits, name)
			}
		}
		c.diff(item, "traits", sortedSet(splitList(info.Traits)), sortedSet(apiTraits))
	}
	return nil
}

func (c *checker) ancestries() error {
	for i, info := range draconic.GetAll() {
		a := draconic.Ancestry(i + 1)
		r, err := c.lib.Subspecies(dndapi.AncestryIndex(a))
		if err != nil {
			return err
		}
		api := ""
		if r.DamageType != nil {
			api = r.DamageType.Name
		}
		c.diff("draconic ancestry "+info.Name, "damage type", info.DamageType, api)
	}
	return nil
}

// subspecies checks the Gnome, Goliath, and Tiefling options: each exists in
// the API, belongs to the right species, and has the same name and spells.
func (c *checker) subspecies() error {
	for _, s := range subspecies.All() {
		info := subspecies.Get(s)
		g, _ := subspecies.GroupOf(s)
		r, err := c.lib.Subspecies(dndapi.SubspeciesIndex(s))
		if err != nil {
			return fmt.Errorf("%s: %w", info.Name, err)
		}
		item := "subspecies " + r.Index

		c.diff(item, "species", dndapi.SpeciesIndex(g.Species), r.Species.Index)
		c.diff(item, "name", g.Name+": "+info.Name, r.Name) // "Giant Ancestry: Cloud's Jaunt"

		var lvl3, lvl5 string
		for _, t := range r.Traits {
			switch t.Level {
			case 3:
				lvl3 = t.Name
			case 5:
				lvl5 = t.Name
			}
		}
		c.diff(item, "level 3 spell", info.Lvl3, lvl3)
		c.diff(item, "level 5 spell", info.Lvl5, lvl5)
	}
	return nil
}

// --- Backgrounds ---

func (c *checker) backgrounds() error {
	for i, info := range background.GetAll() {
		b := background.Background(i + 1)
		r, err := c.lib.Background(b)
		if err != nil {
			return err
		}
		item := "background " + r.Index

		c.diff(item, "ability scores", abilitySet(ability.Abilities(info.Abilities[:])), refSet(r.AbilityScores, ""))
		c.diff(item, "feat", dndapi.FeatIndex(info.Feat), r.Feat.Index)

		var skills, tools []string
		for _, p := range r.Proficiencies {
			switch {
			case strings.HasPrefix(p.Index, "skill-"):
				skills = append(skills, strings.TrimPrefix(p.Index, "skill-"))
			case strings.HasPrefix(p.Name, "Tool: "):
				tools = append(tools, strings.TrimPrefix(p.Name, "Tool: "))
			}
		}
		c.diff(item, "skills", skillSet(info.Skills[:]), sortedSet(skills))
		apiTool := normalize(strings.Join(tools, ", "))
		if apiTool == "" { // a choice, e.g. "Choose one kind of Gaming Set"
			for _, pc := range r.ProficiencyChoices {
				if strings.Contains(normalize(pc.Desc), normalize(info.Tool)) {
					apiTool = normalize(info.Tool)
				}
			}
		}
		c.diff(item, "tool", normalize(info.Tool), apiTool)

		if len(r.EquipmentOptions) > 0 {
			c.diff(item, "equipment",
				normalizeOptions(info.Equipment[:]),
				normalizeOptions(splitOptions(r.EquipmentOptions[0].Desc)))
		}
	}
	return nil
}

// --- Skills and alignments ---

func (c *checker) skills() error {
	// Which ability each skill belongs to, according to the local tables.
	local := map[skill.Skill]string{}
	for i, a := range ability.GetAll() {
		for _, s := range a.Skill {
			local[s] = ability.Get(ability.Ability(i + 1)).Abbr
		}
	}
	for i := range skill.GetAll() {
		s := skill.Skill(i + 1)
		r, err := c.lib.Skill(s)
		if err != nil {
			return err
		}
		c.diff("skill "+r.Index, "ability", local[s], r.AbilityScore.Name)
	}
	return nil
}

func (c *checker) alignments() error {
	for i, info := range alignment.GetAll() {
		a := alignment.Alignment(i + 1)
		r, err := c.lib.Alignment(dndapi.AlignmentIndex(a))
		if err != nil {
			return err
		}
		item := "alignment " + r.Index
		c.diff(item, "abbreviation", info.Abbr, r.Abbreviation)
		c.diff(item, "description", normalizeQuotes(info.Desc), normalizeQuotes(r.Description))
	}
	return nil
}

// --- Helpers ---

func abilitySet(as ability.Abilities) string {
	var s []string
	for _, a := range as {
		s = append(s, strings.ToLower(ability.Get(a).Abbr))
	}
	return sortedSet(s)
}

func skillSet(ss []skill.Skill) string {
	var s []string
	for _, sk := range ss {
		s = append(s, dndapi.SkillIndex(sk))
	}
	return sortedSet(s)
}

// refSet lists the refs' indexes with prefix removed, sorted.
func refSet(refs []dndapi.Ref, prefix string) string {
	var s []string
	for _, r := range refs {
		s = append(s, strings.TrimPrefix(r.Index, prefix))
	}
	return sortedSet(s)
}

func sortedSet(s []string) string {
	s = slices.Clone(s)
	sort.Strings(s)
	return strings.Join(slices.Compact(s), ", ")
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// traitName drops details like " (60 ft.)" so "Darkvision (60 ft.)" matches
// the local "Darkvision".
var parenthetical = regexp.MustCompile(`\s*\([^)]*\)`)

func traitName(s string) string { return parenthetical.ReplaceAllString(s, "") }

// armorKeywords and weaponKeywords reduce training to the categories named,
// since the local text is prose and the API is a list.
func armorKeywords(s string) string {
	s = strings.ToLower(s)
	if strings.Contains(s, "all armor") {
		s += " light medium heavy"
	}
	return keywords(s, "light", "medium", "heavy", "shields")
}

func weaponKeywords(s string) string {
	return keywords(strings.ToLower(s), "simple", "martial")
}

func keywords(s string, words ...string) string {
	var found []string
	for _, k := range words {
		if strings.Contains(s, k) {
			found = append(found, k)
		}
	}
	return strings.Join(found, ", ")
}

// splitOptions turns "(a) X; or (b) Y" or "Choose A or B: (A) X; or (B) Y"
// into ["X", "Y"].
var optionMark = regexp.MustCompile(`\([A-Za-z]\)`)

func splitOptions(desc string) []string {
	parts := optionMark.Split(desc, -1)
	var out []string
	for _, p := range parts[1:] {
		out = append(out, p)
	}
	return out
}

// normalizeOptions compares equipment bundles while ignoring punctuation,
// "and", "or", and curly quotes.
func normalizeOptions(opts []string) string {
	var out []string
	for _, o := range opts {
		out = append(out, normalize(o))
	}
	return strings.Join(out, " | ")
}

var nonWord = regexp.MustCompile(`[^a-z0-9' ]+`)

// crossRefs are the API's pointers to other text, which the local data leaves
// out: "Gaming Set (same as above)", "chosen for the tool proficiency above".
var crossRefs = strings.NewReplacer("same as above", "", " above", "")

func normalize(s string) string {
	s = crossRefs.Replace(strings.ToLower(normalizeQuotes(s)))
	s = nonWord.ReplaceAllString(s, " ")
	var words []string
	for _, w := range strings.Fields(s) {
		if w != "and" && w != "or" {
			words = append(words, w)
		}
	}
	return strings.Join(words, " ")
}

func normalizeQuotes(s string) string {
	return strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`, " -- ", "—").Replace(strings.TrimSpace(s))
}
