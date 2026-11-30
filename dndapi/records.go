package dndapi

// These types hold the parts of the API's records that dndwiz uses. Fields
// the app doesn't need are left out; encoding/json skips them.

// Ref points at another record.
type Ref struct {
	Index string `json:"index"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

// Choice is a "choose N" option, such as skill proficiencies. Desc is the
// API's own summary, e.g. "Choose 2: Arcana, History, ...".
type Choice struct {
	Desc   string `json:"desc"`
	Choose int    `json:"choose"`
	From   struct {
		Options []struct {
			Item Ref `json:"item"`
		} `json:"options"`
	} `json:"from"`
}

// Items lists the records a Choice picks from (empty for equipment bundles).
func (c Choice) Items() []Ref {
	var out []Ref
	for _, o := range c.From.Options {
		if o.Item.Index != "" {
			out = append(out, o.Item)
		}
	}
	return out
}

type Class struct {
	Index          string `json:"index"`
	Name           string `json:"name"`
	PrimaryAbility struct {
		Desc          string `json:"desc"`
		AbilityScores []Ref  `json:"ability_scores"`
		// Classes that let you pick (Fighter: Strength or Dexterity) list the
		// choices here and leave AbilityScores empty.
		Options *Choice `json:"ability_score_options"`
	} `json:"primary_ability"`
	HitDie             int      `json:"hit_die"`
	ProficiencyChoices []Choice `json:"proficiency_choices"`
	Proficiencies      []Ref    `json:"proficiencies"`
	SavingThrows       []Ref    `json:"saving_throws"`
	StartingEquipment  []Choice `json:"starting_equipment_options"`
	ClassLevels        string   `json:"class_levels"` // path to the level table
}

// Feature is a class feature, such as a Wizard's Arcane Recovery.
type Feature struct {
	Index       string `json:"index"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type classLevel struct {
	Level    int   `json:"level"`
	Features []Ref `json:"features"`
}

type Species struct {
	Index string `json:"index"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	// Size is set for species with one size. Species that let you choose
	// (Human, Tiefling) list the choices in SizeOptions instead.
	Size        string `json:"size"`
	SizeOptions *struct {
		Desc string `json:"desc"`
		From struct {
			Options []struct {
				Size string `json:"size"`
			} `json:"options"`
		} `json:"from"`
	} `json:"size_options"`
	Speed      int   `json:"speed"`
	Traits     []Ref `json:"traits"`
	Subspecies []Ref `json:"subspecies"`
}

// Sizes lists the sizes the species can be, e.g. ["Small", "Medium"].
func (s Species) Sizes() []string {
	if s.SizeOptions == nil {
		if s.Size == "" {
			return nil
		}
		return []string{s.Size}
	}
	var sizes []string
	for _, o := range s.SizeOptions.From.Options {
		sizes = append(sizes, o.Size)
	}
	return sizes
}

// Subspecies is a species option such as a Draconic Ancestor or Elven Lineage.
type Subspecies struct {
	Index      string     `json:"index"`
	Name       string     `json:"name"`
	Species    Ref        `json:"species"`
	DamageType *Ref       `json:"damage_type"`
	Traits     []SubTrait `json:"traits"`
}

// SubTrait is a subspecies trait and the character level it's gained at.
type SubTrait struct {
	Ref
	Level int `json:"level"`
}

// Trait is a species or subspecies trait with its rules text.
type Trait struct {
	Index       string `json:"index"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Feat struct {
	Index       string `json:"index"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Background struct {
	Index         string `json:"index"`
	Name          string `json:"name"`
	AbilityScores []Ref  `json:"ability_scores"`
	Feat          struct {
		Ref
		Note string `json:"note"` // e.g. "Wizard" for Magic Initiate (Wizard)
	} `json:"feat"`
	Proficiencies      []Ref    `json:"proficiencies"`
	ProficiencyChoices []Choice `json:"proficiency_choices"` // e.g. Soldier's kind of Gaming Set
	EquipmentOptions   []Choice `json:"equipment_options"`
}

type Alignment struct {
	Index        string `json:"index"`
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
	Description  string `json:"description"`
}

// list is the shape of every list endpoint.
type list struct {
	Results []Ref `json:"results"`
}

type Skill struct {
	Index        string `json:"index"`
	Name         string `json:"name"`
	AbilityScore Ref    `json:"ability_score"`
}
