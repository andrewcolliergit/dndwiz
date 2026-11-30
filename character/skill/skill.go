// Package skill
package skill

type Skill int

const (
	None Skill = iota
	Acrobatics
	AnimalHandling
	Arcana
	Athletics
	Deception
	History
	Insight
	Intimidation
	Investigation
	Medicine
	Nature
	Perception
	Performance
	Persuasion
	Religion
	SleightOfHand
	Stealth
	Survival
)

var All = []Skill{
	Acrobatics,
	AnimalHandling,
	Arcana,
	Athletics,
	Deception,
	History,
	Insight,
	Intimidation,
	Investigation,
	Medicine,
	Nature,
	Perception,
	Performance,
	Persuasion,
	Religion,
	SleightOfHand,
	Stealth,
	Survival,
}

type Info struct {
	Name string
	Desc string // what the skill is used for
}

var skillInfo = [...]Info{
	None: {
		Name: "None",
	},
	Acrobatics: {
		Name: "Acrobatics",
		Desc: "Stay on your feet in a tricky situation, or perform an acrobatic stunt.",
	},
	AnimalHandling: {
		Name: "Animal Handling",
		Desc: "Calm or train an animal, or get an animal to behave in a certain way.",
	},
	Arcana: {
		Name: "Arcana",
		Desc: "Recall lore about spells, magic items, and the planes of existence.",
	},
	Athletics: {
		Name: "Athletics",
		Desc: "Jump farther than normal, stay afloat in rough water, or break something.",
	},
	Deception: {
		Name: "Deception",
		Desc: "Tell a convincing lie, or wear a disguise convincingly.",
	},
	History: {
		Name: "History",
		Desc: "Recall lore about historical events, people, nations, and cultures.",
	},
	Insight: {
		Name: "Insight",
		Desc: "Read a person's mood and intentions.",
	},
	Intimidation: {
		Name: "Intimidation",
		Desc: "Awe or threaten someone into doing what you want.",
	},
	Investigation: {
		Name: "Investigation",
		Desc: "Find obscure information in books, or work out how something works.",
	},
	Medicine: {
		Name: "Medicine",
		Desc: "Diagnose an illness, or work out what killed someone recently.",
	},
	Nature: {
		Name: "Nature",
		Desc: "Recall lore about terrain, plants, animals, and weather.",
	},
	Perception: {
		Name: "Perception",
		Desc: "Use all your senses to notice something that's easy to miss.",
	},
	Performance: {
		Name: "Performance",
		Desc: "Act, tell a story, play music, or dance.",
	},
	Persuasion: {
		Name: "Persuasion",
		Desc: "Honestly and graciously convince someone of something.",
	},
	Religion: {
		Name: "Religion",
		Desc: "Recall lore about gods, religious rituals, and holy symbols.",
	},
	SleightOfHand: {
		Name: "Sleight of Hand",
		Desc: "Pick a pocket, hide a small object, or perform a trick of the hands.",
	},
	Stealth: {
		Name: "Stealth",
		Desc: "Escape notice by moving quietly and hiding behind things.",
	},
	Survival: {
		Name: "Survival",
		Desc: "Follow tracks, forage, find your way in the wild, and avoid natural hazards.",
	},
}

func Get(s Skill) Info {
	return skillInfo[s]
}

func GetAll() []Info {
	return skillInfo[1:]
}
