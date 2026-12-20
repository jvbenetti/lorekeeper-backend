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

// MulticlassEntry tracks additional classes when a character multiclasses.
type MulticlassEntry struct {
	Class      string `json:"class"`
	Subclass   string `json:"subclass,omitempty"`
	Level      int    `json:"level"`
	HitDieType string `json:"hit_die_type,omitempty"`
}

// SavingThrow holds proficiency and bonus modifiers for a single ability saving throw.
type SavingThrow struct {
	Proficient    bool   `json:"proficient"`
	MiscBonus     int    `json:"misc_bonus,omitempty"`
	AdvantageNote string `json:"advantage_note,omitempty"`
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

// SkillEntry holds proficiency, half-proficiency (Jack of All Trades), expertise, and misc bonus for a D&D 5e skill.
type SkillEntry struct {
	Proficient     bool `json:"proficient"`
	HalfProficient bool `json:"half_proficient,omitempty"`
	Expertise      bool `json:"expertise"`
	MiscBonus      int  `json:"misc_bonus,omitempty"`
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

// MovementSpeeds breaks down all D&D 5e movement types (in feet or meters as preferred).
type MovementSpeeds struct {
	Walk   string `json:"walk,omitempty"`
	Fly    string `json:"fly,omitempty"`
	Swim   string `json:"swim,omitempty"`
	Climb  string `json:"climb,omitempty"`
	Burrow string `json:"burrow,omitempty"`
	Hover  bool   `json:"hover,omitempty"`
}

// HitDicePool tracks a hit die pool per die type (useful for multiclassing).
type HitDicePool struct {
	DieType string `json:"die_type"`
	Total   int    `json:"total"`
	Used    int    `json:"used"`
}

// DeathSaves tracks D&D 5e death saving throw successes and failures (0..3).
type DeathSaves struct {
	Successes int `json:"successes"`
	Failures  int `json:"failures"`
}

// ResourceTracker tracks class/combat resources like Ki, Rage, Sorcery Points, Lay on Hands, etc.
type ResourceTracker struct {
	Name    string `json:"name"`
	Current int    `json:"current"`
	Max     int    `json:"max"`
	ResetOn string `json:"reset_on,omitempty"` // SHORT_REST | LONG_REST | DAWN | OTHER
	Notes   string `json:"notes,omitempty"`
}

// CharacterAttack represents a weapon or attack entry on the character sheet.
type CharacterAttack struct {
	Name        string `json:"name"`
	ActionType  string `json:"action_type,omitempty"` // ACTION | BONUS_ACTION | REACTION | FREE
	Ability     string `json:"ability,omitempty"`     // STR | DEX | CON | INT | WIS | CHA
	Proficient  bool   `json:"proficient,omitempty"`
	AttackBonus string `json:"attack_bonus,omitempty"`
	Range       string `json:"range,omitempty"`
	Damage      string `json:"damage,omitempty"`
	DamageType  string `json:"damage_type,omitempty"`
	SaveDC      string `json:"save_dc,omitempty"`
	Properties  string `json:"properties,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// CharacterAction represents non-attack combat actions, bonus actions, or reactions.
type CharacterAction struct {
	Name        string `json:"name"`
	ActionType  string `json:"action_type,omitempty"` // ACTION | BONUS_ACTION | REACTION | SPECIAL
	Description string `json:"description,omitempty"`
	UsesMax     int    `json:"uses_max,omitempty"`
	UsesCurrent int    `json:"uses_current,omitempty"`
	ResetOn     string `json:"reset_on,omitempty"` // SHORT_REST | LONG_REST | DAWN | PASSIVE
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

// PactMagicSlots tracks Warlock Pact Magic slots that recharge on a Short Rest.
type PactMagicSlots struct {
	SlotLevel int `json:"slot_level"`
	Total     int `json:"total"`
	Used      int `json:"used"`
}

// SpellEntry represents a known or prepared spell (levels 0-9) on the character sheet.
type SpellEntry struct {
	Name               string `json:"name"`
	Level              int    `json:"level"`
	School             string `json:"school,omitempty"`
	CastingTime        string `json:"casting_time,omitempty"`
	Range              string `json:"range,omitempty"`
	Components         string `json:"components,omitempty"`
	MaterialComponents string `json:"material_components,omitempty"`
	Duration           string `json:"duration,omitempty"`
	Ritual             bool   `json:"ritual,omitempty"`
	Concentration      bool   `json:"concentration,omitempty"`
	Prepared           bool   `json:"prepared"`
	AlwaysPrepared     bool   `json:"always_prepared,omitempty"`
	Source             string `json:"source,omitempty"`
	Description        string `json:"description,omitempty"`
	HigherLevels       string `json:"higher_levels,omitempty"`
}

// Spellcasting groups spellcasting stats, slots, pact magic, cantrips, and spells.
type Spellcasting struct {
	SpellcastingClass   string          `json:"spellcasting_class,omitempty"`
	SpellcastingAbility string          `json:"spellcasting_ability,omitempty"`
	SpellSaveDC         int             `json:"spell_save_dc"`
	SpellAttackBonus    int             `json:"spell_attack_bonus"`
	MaxPreparedSpells   int             `json:"max_prepared_spells,omitempty"`
	SpellSlots          SpellSlots      `json:"spell_slots"`
	PactMagic           *PactMagicSlots `json:"pact_magic,omitempty"`
	Cantrips            []string        `json:"cantrips,omitempty"`
	Spells              []SpellEntry    `json:"spells,omitempty"`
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
	Name               string `json:"name"`
	Category           string `json:"category,omitempty"` // WEAPON | ARMOR | SHIELD | POTION | SCROLL | WONDROUS | GEAR | AMMUNITION | TOOL | TREASURE
	Rarity             string `json:"rarity,omitempty"`
	Quantity           int    `json:"quantity"`
	Weight             string `json:"weight,omitempty"`
	Value              string `json:"value,omitempty"`
	Container          string `json:"container,omitempty"`
	Equipped           bool   `json:"equipped"`
	RequiresAttunement bool   `json:"requires_attunement,omitempty"`
	Attuned            bool   `json:"attuned"`
	ChargesMax         int    `json:"charges_max,omitempty"`
	ChargesCurrent     int    `json:"charges_current,omitempty"`
	Description        string `json:"description,omitempty"`
}

// FeatureEntry represents a racial trait, background feature, class feature, or feat.
type FeatureEntry struct {
	Name        string `json:"name"`
	Source      string `json:"source,omitempty"`
	LevelGained int    `json:"level_gained,omitempty"`
	Description string `json:"description,omitempty"`
	UsesMax     int    `json:"uses_max,omitempty"`
	UsesCurrent int    `json:"uses_current,omitempty"`
	ResetOn     string `json:"reset_on,omitempty"` // SHORT_REST | LONG_REST | DAWN | PASSIVE
}

// CharacterAppearance holds physical description fields.
type CharacterAppearance struct {
	Age                 string `json:"age,omitempty"`
	Gender              string `json:"gender,omitempty"`
	Pronouns            string `json:"pronouns,omitempty"`
	Height              string `json:"height,omitempty"`
	Weight              string `json:"weight,omitempty"`
	Eyes                string `json:"eyes,omitempty"`
	Skin                string `json:"skin,omitempty"`
	Hair                string `json:"hair,omitempty"`
	DistinguishingMarks string `json:"distinguishing_marks,omitempty"`
}

// CompanionEntry tracks familiars, mounts, animal companions, or summons.
type CompanionEntry struct {
	Name         string `json:"name"`
	Type         string `json:"type,omitempty"` // Familiar, Mount, Steel Defender, Animal Companion
	CreatureType string `json:"creature_type,omitempty"`
	ArmorClass   int    `json:"armor_class,omitempty"`
	MaxHP        int    `json:"max_hp,omitempty"`
	CurrentHP    int    `json:"current_hp,omitempty"`
	Speed        string `json:"speed,omitempty"`
	Notes        string `json:"notes,omitempty"`
}

// SessionNote stores structured campaign journal entries for the character.
type SessionNote struct {
	Title   string `json:"title"`
	Date    string `json:"date,omitempty"`
	Content string `json:"content"`
}

// CharacterSheetData is the complete D&D 5e character sheet stored in JSONB.
type CharacterSheetData struct {
	// 1. Identidade & Multiclasse
	PlayerName   string            `json:"player_name,omitempty"`
	Subrace      string            `json:"subrace,omitempty"`
	Background   string            `json:"background,omitempty"`
	Alignment    string            `json:"alignment,omitempty"`
	Size         string            `json:"size,omitempty"`
	CreatureType string            `json:"creature_type,omitempty"`
	Faith        string            `json:"faith,omitempty"`
	Lifestyle    string            `json:"lifestyle,omitempty"`
	XP           int               `json:"xp"`
	Inspiration  bool              `json:"inspiration"`
	Multiclass   []MulticlassEntry `json:"multiclass,omitempty"`

	// 2. Atributos Base
	Attributes AbilityScores `json:"attributes"`

	// 3. Testes de Resistência
	SavingThrows     SavingThrows `json:"saving_throws"`
	SavingThrowNotes string       `json:"saving_throw_notes,omitempty"`

	// 4. Todas as 18 Perícias
	Skills CharacterSkills `json:"skills"`

	// 5. Combate, Defesas, Sentidos & Vitalidade
	ArmorClass            int               `json:"armor_class"`
	ArmorClassFormula     string            `json:"armor_class_formula,omitempty"`
	InitiativeBonus       int               `json:"initiative_bonus"`
	Speed                 string            `json:"speed,omitempty"`
	Speeds                *MovementSpeeds   `json:"speeds,omitempty"`
	ProficiencyBonus      int               `json:"proficiency_bonus"`
	MaxHP                 int               `json:"max_hp"`
	CurrentHP             int               `json:"current_hp"`
	TempHP                int               `json:"temp_hp"`
	HitDiceTotal          int               `json:"hit_dice_total"`
	HitDiceUsed           int               `json:"hit_dice_used"`
	HitDieType            string            `json:"hit_die_type,omitempty"`
	HitDicePools          []HitDicePool     `json:"hit_dice_pools,omitempty"`
	DeathSaves            DeathSaves        `json:"death_saves"`
	Exhaustion            int               `json:"exhaustion"`
	PassivePerception     int               `json:"passive_perception"`
	PassiveInvestigation  int               `json:"passive_investigation"`
	PassiveInsight        int               `json:"passive_insight"`
	Senses                []string          `json:"senses,omitempty"`
	DamageResistances     []string          `json:"damage_resistances,omitempty"`
	DamageImmunities      []string          `json:"damage_immunities,omitempty"`
	DamageVulnerabilities []string          `json:"damage_vulnerabilities,omitempty"`
	ConditionImmunities   []string          `json:"condition_immunities,omitempty"`
	Conditions            []string          `json:"conditions,omitempty"`
	ConcentratingOn       string            `json:"concentrating_on,omitempty"`
	CombatResources       []ResourceTracker `json:"combat_resources,omitempty"`

	// 6. Ataques, Armas & Ações Especiais
	Attacks        []CharacterAttack `json:"attacks,omitempty"`
	SpecialActions []CharacterAction `json:"special_actions,omitempty"`

	// 7. Magias (Spellcasting)
	Spellcasting *Spellcasting `json:"spellcasting,omitempty"`

	// 8. Equipamento, Carga, Sintonização & Tesouro
	Currency           Currency        `json:"currency"`
	CarryingCapacityLb float64         `json:"carrying_capacity_lb,omitempty"`
	AttunementSlotsMax int             `json:"attunement_slots_max,omitempty"`
	Treasure           string          `json:"treasure,omitempty"`
	Inventory          []InventoryItem `json:"inventory,omitempty"`

	// 9. Características, Talentos & Proficiências
	BackgroundFeature   *FeatureEntry  `json:"background_feature,omitempty"`
	RacialTraits        []FeatureEntry `json:"racial_traits,omitempty"`
	ClassFeatures       []FeatureEntry `json:"class_features,omitempty"`
	Feats               []FeatureEntry `json:"feats,omitempty"`
	ArmorProficiencies  []string       `json:"armor_proficiencies,omitempty"`
	WeaponProficiencies []string       `json:"weapon_proficiencies,omitempty"`
	ToolProficiencies   []string       `json:"tool_proficiencies,omitempty"`
	OtherProficiencies  []string       `json:"other_proficiencies,omitempty"`
	Languages           []string       `json:"languages,omitempty"`

	// 10. Roleplay, Aparência, Companheiros & Diário
	PersonalityTraits      string              `json:"personality_traits,omitempty"`
	Ideals                 string              `json:"ideals,omitempty"`
	Bonds                  string              `json:"bonds,omitempty"`
	Flaws                  string              `json:"flaws,omitempty"`
	Appearance             CharacterAppearance `json:"appearance"`
	Backstory              string              `json:"backstory,omitempty"`
	OrganizationName       string              `json:"organization_name,omitempty"`
	OrganizationSymbolURL  string              `json:"organization_symbol_url,omitempty"`
	AlliesAndOrganizations string              `json:"allies_and_organizations,omitempty"`
	Companions             []CompanionEntry    `json:"companions,omitempty"`
	Quests                 []string            `json:"quests,omitempty"`
	SessionNotes           []SessionNote       `json:"session_notes,omitempty"`
	Notes                  string              `json:"notes,omitempty"`
}

// ProficiencyBonusForLevel returns the standard D&D 5e proficiency bonus for character levels 1..20.
func ProficiencyBonusForLevel(level int) int {
	if level < 1 {
		return 2
	}
	return 2 + (level-1)/4
}

// DefaultCharacterSheetData builds a ready-to-render D&D 5e starting sheet with standard base values.
func DefaultCharacterSheetData(level int) CharacterSheetData {
	if level < 1 {
		level = 1
	}
	return CharacterSheetData{
		Size:         "Medium",
		CreatureType: "Humanoid",
		Attributes: AbilityScores{
			STR: 10,
			DEX: 10,
			CON: 10,
			INT: 10,
			WIS: 10,
			CHA: 10,
		},
		ArmorClass:           10,
		Speed:                "30 ft.",
		Speeds:               &MovementSpeeds{Walk: "30 ft."},
		ProficiencyBonus:     ProficiencyBonusForLevel(level),
		MaxHP:                10,
		CurrentHP:            10,
		HitDiceTotal:         level,
		HitDieType:           "d8",
		PassivePerception:    10,
		PassiveInvestigation: 10,
		PassiveInsight:       10,
		CarryingCapacityLb:   150, // STR 10 * 15 lb.
		AttunementSlotsMax:   3,
	}
}
