// Package subspecies holds the species options that aren't Draconic Ancestry
// or Elven Lineage: Gnomish Lineage, Goliath Giant Ancestry, and Tiefling
// Fiendish Legacy (2024 rules).
package subspecies

import "dndwiz/character/species"

// Subspecies is one option, such as Forest Gnome or Infernal.
type Subspecies int

const (
	None Subspecies = iota
	ForestGnome
	RockGnome
	CloudsJaunt
	FiresBurn
	FrostsChill
	HillsTumble
	StonesEndurance
	StormsThunder
	Abyssal
	Chthonic
	Infernal
)

// Group is the name of a species' choice and its options, e.g. Gnome's
// "Gnomish Lineage".
type Group struct {
	Species species.Species
	Name    string // e.g. "Gnomish Lineage"
	Options []Subspecies
	Desc    string
}

type Info struct {
	Name     string // e.g. "Forest Gnome", "Cloud's Jaunt", "Abyssal"
	Tagline  string // how it reads before the class, e.g. "Abyssal Tiefling"
	Desc     string // flavor
	Benefit  string // what it gives at level 1
	Lvl3     string // spell gained at level 3 (Fiendish Legacy only)
	Lvl5     string // spell gained at level 5 (Fiendish Legacy only)
	APIIndex string // the D&D API's subspecies index
}

var groups = []Group{
	{
		Species: species.Gnome,
		Name:    "Gnomish Lineage",
		Options: []Subspecies{ForestGnome, RockGnome},
		Desc: "Gnomes come from magical lineages. Choose one; Intelligence, Wisdom, or Charisma " +
			"is your spellcasting ability for its spells (choose when you pick the lineage).",
	},
	{
		Species: species.Goliath,
		Name:    "Giant Ancestry",
		Options: []Subspecies{CloudsJaunt, FiresBurn, FrostsChill, HillsTumble, StonesEndurance, StormsThunder},
		Desc: "Goliaths are descended from giants. Choose one supernatural boon from your " +
			"ancestry. You can use it a number of times equal to your Proficiency Bonus, and " +
			"regain all uses when you finish a Long Rest.",
	},
	{
		Species: species.Tiefling,
		Name:    "Fiendish Legacy",
		Options: []Subspecies{Abyssal, Chthonic, Infernal},
		Desc: "Tieflings carry a fiendish legacy. Choose one: it gives a damage resistance and " +
			"a cantrip at level 1, and a spell at levels 3 and 5. You can cast those spells once " +
			"each without a spell slot per Long Rest.",
	},
}

var info = [...]Info{
	None: {Name: "None"},
	ForestGnome: {
		Name:     "Forest Gnome",
		Tagline:  "Forest Gnome",
		Desc:     "Forest gnomes live hidden in woodlands, using illusion and a bond with small animals to stay unseen.",
		Benefit:  "You know the Minor Illusion cantrip. You always have Speak with Animals prepared and can cast it without a spell slot a number of times equal to your Proficiency Bonus per Long Rest.",
		APIIndex: "gnomish-lineage-forest-gnome",
	},
	RockGnome: {
		Name:     "Rock Gnome",
		Tagline:  "Rock Gnome",
		Desc:     "Rock gnomes are inventors and tinkerers, never happier than when building something clever.",
		Benefit:  "You know the Mending and Prestidigitation cantrips. You can spend 10 minutes casting Prestidigitation to build a Tiny clockwork device, such as a toy, fire starter, or music box.",
		APIIndex: "gnomish-lineage-rock-gnome",
	},
	CloudsJaunt: {
		Name:     "Cloud's Jaunt",
		Tagline:  "Cloud Goliath",
		Desc:     "Descended from cloud giants, masters of the sky and of vanishing in a mist.",
		Benefit:  "As a Bonus Action, you magically teleport up to 30 feet to an unoccupied space you can see.",
		APIIndex: "giant-ancestry-clouds-jaunt",
	},
	FiresBurn: {
		Name:     "Fire's Burn",
		Tagline:  "Fire Goliath",
		Desc:     "Descended from fire giants, master smiths whose strikes carry the heat of the forge.",
		Benefit:  "When you hit a target with an attack roll and deal damage to it, you can also deal 1d10 Fire damage to it.",
		APIIndex: "giant-ancestry-fires-burn",
	},
	FrostsChill: {
		Name:     "Frost's Chill",
		Tagline:  "Frost Goliath",
		Desc:     "Descended from frost giants, raiders of the frozen north.",
		Benefit:  "When you hit a target with an attack roll and deal damage to it, you can also deal 1d6 Cold damage to it and reduce its Speed by 10 feet until the start of your next turn.",
		APIIndex: "giant-ancestry-frosts-chill",
	},
	HillsTumble: {
		Name:     "Hill's Tumble",
		Tagline:  "Hill Goliath",
		Desc:     "Descended from hill giants, who knock their foes flat with sheer weight.",
		Benefit:  "When you hit a Large or smaller creature with an attack roll and deal damage to it, you can give it the Prone condition.",
		APIIndex: "giant-ancestry-hills-tumble",
	},
	StonesEndurance: {
		Name:     "Stone's Endurance",
		Tagline:  "Stone Goliath",
		Desc:     "Descended from stone giants, patient and as hard to break as the mountains.",
		Benefit:  "When you take damage, you can take a Reaction to roll 1d12, add your Constitution modifier, and reduce the damage by that total.",
		APIIndex: "giant-ancestry-stones-endurance",
	},
	StormsThunder: {
		Name:     "Storm's Thunder",
		Tagline:  "Storm Goliath",
		Desc:     "Descended from storm giants, whose anger answers with thunder.",
		Benefit:  "When you take damage from a creature within 60 feet of you, you can take a Reaction to deal 1d8 Thunder damage to it.",
		APIIndex: "giant-ancestry-storms-thunder",
	},
	Abyssal: {
		Name:     "Abyssal",
		Tagline:  "Abyssal Tiefling",
		Desc:     "Touched by the chaotic demons of the Abyss.",
		Benefit:  "You have Resistance to Poison damage, and you know the Poison Spray cantrip.",
		Lvl3:     "Ray of Sickness",
		Lvl5:     "Hold Person",
		APIIndex: "fiendish-legacy-abyssal",
	},
	Chthonic: {
		Name:     "Chthonic",
		Tagline:  "Chthonic Tiefling",
		Desc:     "Touched by the death-haunted fiends of Carceri and Gehenna.",
		Benefit:  "You have Resistance to Necrotic damage, and you know the Chill Touch cantrip.",
		Lvl3:     "False Life",
		Lvl5:     "Ray of Enfeeblement",
		APIIndex: "fiendish-legacy-chthonic",
	},
	Infernal: {
		Name:     "Infernal",
		Tagline:  "Infernal Tiefling",
		Desc:     "Touched by the scheming devils of the Nine Hells.",
		Benefit:  "You have Resistance to Fire damage, and you know the Fire Bolt cantrip.",
		Lvl3:     "Hellish Rebuke",
		Lvl5:     "Darkness",
		APIIndex: "fiendish-legacy-infernal",
	},
}

func Get(s Subspecies) Info {
	if s < 0 || int(s) >= len(info) {
		return info[None]
	}
	return info[s]
}

// All lists every option.
func All() []Subspecies {
	out := make([]Subspecies, 0, len(info)-1)
	for i := 1; i < len(info); i++ {
		out = append(out, Subspecies(i))
	}
	return out
}

// For returns the choice the species offers, if any.
func For(s species.Species) (Group, bool) {
	for _, g := range groups {
		if g.Species == s {
			return g, true
		}
	}
	return Group{}, false
}

// GroupOf returns the group an option belongs to.
func GroupOf(s Subspecies) (Group, bool) {
	for _, g := range groups {
		for _, o := range g.Options {
			if o == s {
				return g, true
			}
		}
	}
	return Group{}, false
}
