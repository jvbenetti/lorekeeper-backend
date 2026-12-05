package models

// AbilityScores holds the 6 core D&D 5e ability scores.
type AbilityScores struct {
	STR int `json:"STR"`
	DEX int `json:"DEX"`
	CON int `json:"CON"`
	INT int `json:"INT"`
	WIS int `json:"WIS"`
	CHA int `json:"CHA"`
}

// SavingThrow holds proficiency state for a single ability saving throw.
type SavingThrow struct {
	Proficient bool `json:"proficient"`
}

// SavingThrows holds proficiency states for all 6 D&D 5e saving throws.
type SavingThrows struct {
	STR SavingThrow `json:"STR"`
	DEX SavingThrow `json:"DEX"`
	CON SavingThrow `json:"CON"`
	INT SavingThrow `json:"INT"`
	WIS SavingThrow `json:"WIS"`
	CHA SavingThrow `json:"CHA"`
}

// SkillEntry holds proficiency and expertise flags for a single D&D 5e skill.
type SkillEntry struct {
	Proficient bool `json:"proficient"`
	Expertise  bool `json:"expertise"`
}

// CharacterSkills covers all 18 standard D&D 5e skills.
type CharacterSkills struct {
	Acrobatics     SkillEntry `json:"acrobatics"`
	AnimalHandling SkillEntry `json:"animal_handling"`
	Arcana         SkillEntry `json:"arcana"`
	Athletics      SkillEntry `json:"athletics"`
	Deception      SkillEntry `json:"deception"`
	History        SkillEntry `json:"history"`
	Insight        SkillEntry `json:"insight"`
	Intimidation   SkillEntry `json:"intimidation"`
	Investigation  SkillEntry `json:"investigation"`
	Medicine       SkillEntry `json:"medicine"`
	Nature         SkillEntry `json:"nature"`
	Perception     SkillEntry `json:"perception"`
	Performance    SkillEntry `json:"performance"`
	Persuasion     SkillEntry `json:"persuasion"`
	Religion       SkillEntry `json:"religion"`
	SleightOfHand  SkillEntry `json:"sleight_of_hand"`
	Stealth        SkillEntry `json:"stealth"`
	Survival       SkillEntry `json:"survival"`
}

// DeathSaves tracks D&D 5e death saving throw successes and failures.
type DeathSaves struct {
	Successes int `json:"successes"`
	Failures  int `json:"failures"`
}

// CharacterAttack represents a weapon or attack entry on the character sheet.
type CharacterAttack struct {
	Name        string `json:"name"`
	AttackBonus string `json:"attack_bonus,omitempty"`
	Damage      string `json:"damage,omitempty"`
	DamageType  string `json:"damage_type,omitempty"`
	Properties  string `json:"properties,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// SpellSlotLevel tracks total and expended slots for a single spell circle.
type SpellSlotLevel struct {
	Total int `json:"total"`
	Used  int `json:"used"`
}

// SpellSlots tracks spell slots for circles 1 through 9.
type SpellSlots struct {
	Level1 SpellSlotLevel `json:"1"`
	Level2 SpellSlotLevel `json:"2"`
	Level3 SpellSlotLevel `json:"3"`
	Level4 SpellSlotLevel `json:"4"`
	Level5 SpellSlotLevel `json:"5"`
	Level6 SpellSlotLevel `json:"6"`
	Level7 SpellSlotLevel `json:"7"`
	Level8 SpellSlotLevel `json:"8"`
	Level9 SpellSlotLevel `json:"9"`
}

// SpellEntry represents a known or prepared spell on the character sheet.
type SpellEntry struct {
	Name        string `json:"name"`
	Level       int    `json:"level"`
	School      string `json:"school,omitempty"`
	CastingTime string `json:"casting_time,omitempty"`
	Range       string `json:"range,omitempty"`
	Components  string `json:"components,omitempty"`
	Duration    string `json:"duration,omitempty"`
	Prepared    bool   `json:"prepared"`
	Description string `json:"description,omitempty"`
}

// Spellcasting groups spellcasting stats, slots, cantrips, and spells.
type Spellcasting struct {
	SpellcastingAbility string       `json:"spellcasting_ability,omitempty"`
	SpellSaveDC         int          `json:"spell_save_dc"`
	SpellAttackBonus    int          `json:"spell_attack_bonus"`
	SpellSlots          SpellSlots   `json:"spell_slots"`
	Cantrips            []string     `json:"cantrips,omitempty"`
	Spells              []SpellEntry `json:"spells,omitempty"`
}

// Currency tracks D&D 5e coinage.
type Currency struct {
	CP int `json:"cp"`
	SP int `json:"sp"`
	EP int `json:"ep"`
	GP int `json:"gp"`
	PP int `json:"pp"`
}

// InventoryItem represents an item carried by the character.
type InventoryItem struct {
	Name        string `json:"name"`
	Quantity    int    `json:"quantity"`
	Weight      string `json:"weight,omitempty"`
	Equipped    bool   `json:"equipped"`
	Attuned     bool   `json:"attuned"`
	Description string `json:"description,omitempty"`
}

// FeatureEntry represents a racial trait, class feature, or feat with optional resource tracking.
type FeatureEntry struct {
	Name        string `json:"name"`
	Source      string `json:"source,omitempty"`
	Description string `json:"description,omitempty"`
	UsesMax     int    `json:"uses_max,omitempty"`
	UsesCurrent int    `json:"uses_current,omitempty"`
}

// CharacterAppearance holds physical description fields.
type CharacterAppearance struct {
	Age    string `json:"age,omitempty"`
	Height string `json:"height,omitempty"`
	Weight string `json:"weight,omitempty"`
	Eyes   string `json:"eyes,omitempty"`
	Skin   string `json:"skin,omitempty"`
	Hair   string `json:"hair,omitempty"`
}

// CharacterSheetData is the complete D&D 5e character sheet stored in JSONB.
type CharacterSheetData struct {
	// 1. Identidade
	Subrace     string `json:"subrace,omitempty"`
	Background  string `json:"background,omitempty"`
	Alignment   string `json:"alignment,omitempty"`
	XP          int    `json:"xp"`
	Inspiration bool   `json:"inspiration"`

	// 2. Atributos Base
	Attributes AbilityScores `json:"attributes"`

	// 3. Testes de Resistência
	SavingThrows SavingThrows `json:"saving_throws"`

	// 4. Todas as 18 Perícias
	Skills CharacterSkills `json:"skills"`

	// 5. Combate e Vitalidade
	ArmorClass           int        `json:"armor_class"`
	InitiativeBonus      int        `json:"initiative_bonus"`
	Speed                string     `json:"speed,omitempty"`
	ProficiencyBonus     int        `json:"proficiency_bonus"`
	MaxHP                int        `json:"max_hp"`
	CurrentHP            int        `json:"current_hp"`
	TempHP               int        `json:"temp_hp"`
	HitDiceTotal         int        `json:"hit_dice_total"`
	HitDiceUsed          int        `json:"hit_dice_used"`
	HitDieType           string     `json:"hit_die_type,omitempty"`
	DeathSaves           DeathSaves `json:"death_saves"`
	PassivePerception    int        `json:"passive_perception"`
	PassiveInvestigation int        `json:"passive_investigation"`
	PassiveInsight       int        `json:"passive_insight"`
	Conditions           []string   `json:"conditions,omitempty"`

	// 6. Ataques e Armas
	Attacks []CharacterAttack `json:"attacks,omitempty"`

	// 7. Magias (Spellcasting)
	Spellcasting *Spellcasting `json:"spellcasting,omitempty"`

	// 8. Equipamento e Moedas
	Currency  Currency        `json:"currency"`
	Inventory []InventoryItem `json:"inventory,omitempty"`

	// 9. Características, Talentos e Proficiências
	RacialTraits        []FeatureEntry `json:"racial_traits,omitempty"`
	ClassFeatures       []FeatureEntry `json:"class_features,omitempty"`
	Feats               []FeatureEntry `json:"feats,omitempty"`
	ArmorProficiencies  []string       `json:"armor_proficiencies,omitempty"`
	WeaponProficiencies []string       `json:"weapon_proficiencies,omitempty"`
	ToolProficiencies   []string       `json:"tool_proficiencies,omitempty"`
	Languages           []string       `json:"languages,omitempty"`

	// 10. Roleplay e Aparência
	PersonalityTraits      string              `json:"personality_traits,omitempty"`
	Ideals                 string              `json:"ideals,omitempty"`
	Bonds                  string              `json:"bonds,omitempty"`
	Flaws                  string              `json:"flaws,omitempty"`
	Appearance             CharacterAppearance `json:"appearance"`
	Backstory              string              `json:"backstory,omitempty"`
	AlliesAndOrganizations string              `json:"allies_and_organizations,omitempty"`
	Notes                  string              `json:"notes,omitempty"`
}
