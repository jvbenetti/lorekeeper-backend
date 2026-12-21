package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/jvbenetti/lorekeeper-backend.git/internal/dto/response"
	appmiddleware "github.com/jvbenetti/lorekeeper-backend.git/internal/middleware"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type memoryCharacterStore struct {
	nextID uint
	items  map[uint]*models.Character
}

func newMemoryCharacterStore() *memoryCharacterStore {
	return &memoryCharacterStore{
		nextID: 1,
		items:  make(map[uint]*models.Character),
	}
}

func (m *memoryCharacterStore) Create(ch *models.Character) error {
	now := time.Now()
	cp := *ch
	cp.ID = m.nextID
	cp.CreatedAt = now
	cp.UpdatedAt = now
	m.nextID++
	*ch = cp
	m.items[cp.ID] = &cp
	return nil
}

func (m *memoryCharacterStore) GetByID(id uint) (*models.Character, error) {
	ch, ok := m.items[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *ch
	return &cp, nil
}

func (m *memoryCharacterStore) GetAllByUserID(userID uint) ([]models.Character, error) {
	var out []models.Character
	for _, ch := range m.items {
		if ch.UserID == userID {
			out = append(out, *ch)
		}
	}
	return out, nil
}

func (m *memoryCharacterStore) GetAll() ([]models.Character, error) {
	var out []models.Character
	for _, ch := range m.items {
		out = append(out, *ch)
	}
	return out, nil
}

func (m *memoryCharacterStore) Update(ch *models.Character) error {
	if _, ok := m.items[ch.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	cp := *ch
	cp.UpdatedAt = time.Now()
	*ch = cp
	m.items[cp.ID] = &cp
	return nil
}

func (m *memoryCharacterStore) Delete(id uint) error {
	if _, ok := m.items[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(m.items, id)
	return nil
}

func newTestCharacterServer(store *memoryCharacterStore) *echo.Echo {
	e := echo.New()
	h := &CharacterHandler{Repo: store}
	authGroup := e.Group("/api/v1")
	authGroup.Use(appmiddleware.AuthMiddleware(testJWTSecret))
	authGroup.POST("/characters", h.Create)
	authGroup.GET("/characters", h.GetAll)
	authGroup.GET("/characters/:id", h.GetByID)
	authGroup.PUT("/characters/:id", h.Update)
	authGroup.DELETE("/characters/:id", h.Delete)
	return e
}

func mustTokenForUser(t *testing.T, id uint, email string, role models.UserRole) string {
	t.Helper()
	resp, err := generateAuthResponse(&models.User{
		ID:    id,
		Name:  email,
		Email: email,
		Role:  role,
	}, testJWTSecret)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return resp.Token
}

func TestCharacterCreateIgnoresBodyUserIDAndValidatesSheet(t *testing.T) {
	setupAuthEnv(t)
	store := newMemoryCharacterStore()
	e := newTestCharacterServer(store)

	player1Token := mustTokenForUser(t, 10, "p1@example.com", models.RolePlayer)

	// Valid full D&D 5e character sheet; attempts to spoof user_id=999 in body
	createRec := doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"user_id":    999,
		"name":       "Lyra Valen",
		"class":      "Wizard",
		"subclass":   "School of Evocation",
		"race":       "Elf",
		"level":      5,
		"avatar_url": "https://cdn.example.com/lyra.png",
		"is_public":  false,
		"sheet_data": map[string]any{
			"subrace":     "High Elf",
			"background":  "Sage",
			"alignment":   "Chaotic Good",
			"xp":          6500,
			"inspiration": true,
			"attributes":  map[string]int{"STR": 8, "DEX": 14, "CON": 14, "INT": 18, "WIS": 12, "CHA": 10},
			"saving_throws": map[string]any{
				"INT": map[string]bool{"proficient": true},
				"WIS": map[string]bool{"proficient": true},
			},
			"skills": map[string]any{
				"arcana":        map[string]bool{"proficient": true, "expertise": true},
				"investigation": map[string]bool{"proficient": true, "expertise": false},
			},
			"armor_class":        15,
			"initiative_bonus":   2,
			"speed":              "30 ft.",
			"proficiency_bonus":  3,
			"max_hp":             32,
			"current_hp":         28,
			"temp_hp":            5,
			"hit_dice_total":     5,
			"hit_dice_used":      1,
			"hit_die_type":       "d6",
			"death_saves":        map[string]int{"successes": 0, "failures": 0},
			"passive_perception": 14,
			"conditions":         []string{"Concentrating"},
			"attacks": []map[string]string{
				{"name": "Fire Bolt", "attack_bonus": "+7", "damage": "2d10", "damage_type": "Fire"},
			},
			"spellcasting": map[string]any{
				"spellcasting_ability": "INT",
				"spell_save_dc":        15,
				"spell_attack_bonus":   7,
				"spell_slots": map[string]any{
					"1": map[string]int{"total": 4, "used": 1},
					"3": map[string]int{"total": 2, "used": 0},
				},
				"cantrips": []string{"Fire Bolt", "Mage Hand", "Prestidigitation"},
				"spells": []map[string]any{
					{"name": "Fireball", "level": 3, "school": "Evocation", "prepared": true},
				},
			},
			"currency": map[string]int{"cp": 10, "sp": 25, "ep": 0, "gp": 140, "pp": 2},
			"inventory": []map[string]any{
				{"name": "Spellbook", "quantity": 1, "weight": "3 lb.", "equipped": true, "attuned": false},
			},
			"class_features": []map[string]any{
				{"name": "Arcane Recovery", "source": "Wizard 1", "uses_max": 1, "uses_current": 1},
			},
			"languages": []string{"Common", "Elvish", "Draconic"},
			"appearance": map[string]string{
				"age": "124", "height": "5'7\"", "eyes": "Violet", "hair": "Silver",
			},
			"backstory": "Ex-apprentice of the Obsidian Spire.",
		},
	}, player1Token)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", createRec.Code, createRec.Body.String())
	}

	var created response.CharacterResponse
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created character: %v", err)
	}
	if created.UserID != 10 {
		t.Fatalf("expected UserID=10 from JWT, got %d", created.UserID)
	}
	if created.Level != 5 || created.Name != "Lyra Valen" {
		t.Fatalf("unexpected character payload: %+v", created)
	}

	// Reject unknown fields inside sheet_data
	badSheetRec := doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"name": "Invalid Sheet",
		"sheet_data": map[string]any{
			"unknown_dnd_field": 123,
		},
	}, player1Token)
	if badSheetRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for unknown sheet_data field, got %d", badSheetRec.Code)
	}
}

func TestCharacterDefaultSheetAndExpandedDnD5eFields(t *testing.T) {
	setupAuthEnv(t)
	store := newMemoryCharacterStore()
	e := newTestCharacterServer(store)
	token := mustTokenForUser(t, 42, "hero@example.com", models.RolePlayer)

	// 1. Creating without sheet_data initializes a valid D&D 5e starting sheet
	minimalRec := doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"name":  "Bram Ironfoot",
		"class": "Fighter",
		"race":  "Dwarf",
		"level": 5,
	}, token)
	if minimalRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", minimalRec.Code, minimalRec.Body.String())
	}

	var minimalResp response.CharacterResponse
	if err := json.Unmarshal(minimalRec.Body.Bytes(), &minimalResp); err != nil {
		t.Fatalf("decode minimal character: %v", err)
	}
	var defaultSheet models.CharacterSheetData
	if err := json.Unmarshal(minimalResp.SheetData, &defaultSheet); err != nil {
		t.Fatalf("expected initialized default sheet_data, got err: %v", err)
	}
	if defaultSheet.Attributes.STR != 10 || defaultSheet.ProficiencyBonus != 3 || defaultSheet.AttunementSlotsMax != 3 || defaultSheet.Size != "Medium" {
		t.Fatalf("unexpected default sheet values: %+v", defaultSheet)
	}

	// 2. Full expanded D&D 5e fields (multiclass, combat resources, pact magic, companions, session notes)
	richRec := doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"name":  "Seraphina Dusk",
		"class": "Warlock",
		"level": 7,
		"sheet_data": map[string]any{
			"player_name":   "João",
			"size":          "Medium",
			"creature_type": "Humanoid",
			"faith":         "The Raven Queen",
			"lifestyle":     "Modest",
			"multiclass": []map[string]any{
				{"class": "Paladin", "subclass": "Oath of Vengeance", "level": 2, "hit_die_type": "d10"},
			},
			"attributes":         map[string]int{"STR": 14, "DEX": 12, "CON": 14, "INT": 10, "WIS": 12, "CHA": 18},
			"saving_throw_notes": "Advantage on saving throws against being charmed",
			"saving_throws": map[string]any{
				"CHA": map[string]any{"proficient": true, "misc_bonus": 1, "advantage_note": "Fey Ancestry"},
			},
			"skills": map[string]any{
				"persuasion": map[string]any{"proficient": true, "expertise": false, "misc_bonus": 2},
				"history":    map[string]any{"proficient": false, "half_proficient": true, "expertise": false},
			},
			"armor_class":         17,
			"armor_class_formula": "Breastplate (14) + DEX (1) + Shield (2)",
			"speeds":              map[string]any{"walk": "30 ft.", "fly": "30 ft.", "hover": false},
			"exhaustion":          1,
			"senses":              []string{"Darkvision 120 ft."},
			"damage_resistances":  []string{"Necrotic", "Radiant"},
			"condition_immunities": []string{"Sleep"},
			"concentrating_on":    "Hex",
			"hit_dice_pools": []map[string]any{
				{"die_type": "d8", "total": 5, "used": 1},
				{"die_type": "d10", "total": 2, "used": 0},
			},
			"combat_resources": []map[string]any{
				{"name": "Lay on Hands", "current": 10, "max": 10, "reset_on": "LONG_REST"},
			},
			"attacks": []map[string]any{
				{"name": "Pact Longsword", "action_type": "ACTION", "ability": "CHA", "proficient": true, "attack_bonus": "+7", "range": "5 ft.", "damage": "1d8 + 4", "damage_type": "Slashing"},
			},
			"special_actions": []map[string]any{
				{"name": "Hexblade's Curse", "action_type": "BONUS_ACTION", "uses_max": 1, "uses_current": 1, "reset_on": "SHORT_REST"},
			},
			"spellcasting": map[string]any{
				"spellcasting_class":   "Warlock",
				"spellcasting_ability": "CHA",
				"spell_save_dc":        15,
				"spell_attack_bonus":   7,
				"max_prepared_spells":  6,
				"pact_magic":           map[string]int{"slot_level": 3, "total": 2, "used": 1},
				"spells": []map[string]any{
					{"name": "Hex", "level": 1, "concentration": true, "ritual": false, "prepared": true, "always_prepared": true, "source": "Warlock", "material_components": "Petrified eye of a newt", "higher_levels": "Duration increases to 8 hours at 3rd level."},
				},
			},
			"carrying_capacity_lb": 210,
			"attunement_slots_max": 3,
			"treasure":             "2x Ruby (500 gp each)",
			"inventory": []map[string]any{
				{"name": "Rod of the Pact Keeper +1", "category": "WONDROUS", "rarity": "Uncommon", "quantity": 1, "weight": "2 lb.", "value": "1200 gp", "container": "Belt", "equipped": true, "requires_attunement": true, "attuned": true, "charges_max": 1, "charges_current": 1},
			},
			"background_feature": map[string]any{
				"name": "Shelter of the Faithful", "source": "Acolyte", "reset_on": "PASSIVE",
			},
			"other_proficiencies":     []string{"Land Vehicles"},
			"organization_name":       "Order of the Shrouded Moon",
			"organization_symbol_url": "https://cdn.example.com/order-crest.png",
			"appearance": map[string]string{
				"gender": "Female", "pronouns": "she/her", "distinguishing_marks": "Silver crescent scar on left wrist",
			},
			"companions": []map[string]any{
				{"name": "Nyx", "type": "Familiar", "creature_type": "Fey (Owl)", "armor_class": 11, "max_hp": 1, "current_hp": 1, "speed": "5 ft., fly 60 ft."},
			},
			"quests": []string{"Recover the Shattered Crown from Lamúria"},
			"session_notes": []map[string]string{
				{"title": "Session 12 - The Catacombs", "date": "2026-12-20", "content": "Discovered the hidden altar beneath Lamúria."},
			},
		},
	}, token)
	if richRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for expanded sheet, got %d: %s", richRec.Code, richRec.Body.String())
	}

	// 3. Semantic validation errors on expanded fields
	invalidCases := []struct {
		name string
		body map[string]any
	}{
		{"exhaustion out of range", map[string]any{"name": "Bad", "sheet_data": map[string]any{"exhaustion": 7}}},
		{"death saves out of range", map[string]any{"name": "Bad", "sheet_data": map[string]any{"death_saves": map[string]int{"successes": 4, "failures": 0}}}},
		{"invalid spell level", map[string]any{"name": "Bad", "sheet_data": map[string]any{"spellcasting": map[string]any{"spells": []map[string]any{{"name": "Mega", "level": 10}}}}}},
		{"invalid organization_symbol_url", map[string]any{"name": "Bad", "sheet_data": map[string]any{"organization_symbol_url": "ftp://invalid"}}},
		{"invalid multiclass level", map[string]any{"name": "Bad", "sheet_data": map[string]any{"multiclass": []map[string]any{{"class": "Rogue", "level": 0}}}}},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/characters", tc.body, token)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 Bad Request for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCharacterAntiIDORAndAdminAccess(t *testing.T) {
	setupAuthEnv(t)
	store := newMemoryCharacterStore()
	e := newTestCharacterServer(store)

	p1Token := mustTokenForUser(t, 1, "p1@example.com", models.RolePlayer)
	p2Token := mustTokenForUser(t, 2, "p2@example.com", models.RolePlayer)
	adminToken := mustTokenForUser(t, 99, "dm@example.com", models.RoleAdmin)

	// P1 creates private and public characters; P2 creates one private character
	privRec := doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"name":      "P1 Private",
		"is_public": false,
	}, p1Token)
	var p1Priv response.CharacterResponse
	_ = json.Unmarshal(privRec.Body.Bytes(), &p1Priv)

	pubRec := doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"name":      "P1 Public",
		"is_public": true,
	}, p1Token)
	var p1Pub response.CharacterResponse
	_ = json.Unmarshal(pubRec.Body.Bytes(), &p1Pub)

	_ = doRequest(t, e, http.MethodPost, "/api/v1/characters", map[string]any{
		"name":      "P2 Private",
		"is_public": false,
	}, p2Token)

	// GET /characters: P1 sees only their 2 characters even if passing ?all=true
	p1ListRec := doRequest(t, e, http.MethodGet, "/api/v1/characters?all=true", nil, p1Token)
	var p1List []response.CharacterSummaryResponse
	_ = json.Unmarshal(p1ListRec.Body.Bytes(), &p1List)
	if len(p1List) != 2 {
		t.Fatalf("expected 2 characters for P1, got %d", len(p1List))
	}

	// GET /characters?all=true as ADMIN returns all 3
	adminAllRec := doRequest(t, e, http.MethodGet, "/api/v1/characters?all=true", nil, adminToken)
	var adminAll []response.CharacterSummaryResponse
	_ = json.Unmarshal(adminAllRec.Body.Bytes(), &adminAll)
	if len(adminAll) != 3 {
		t.Fatalf("expected 3 characters for ADMIN with ?all=true, got %d", len(adminAll))
	}

	// GET /characters/:id anti-IDOR checks
	p1PrivID := strconv.FormatUint(uint64(p1Priv.ID), 10)
	p1PubID := strconv.FormatUint(uint64(p1Pub.ID), 10)

	if rec := doRequest(t, e, http.MethodGet, "/api/v1/characters/"+p1PrivID, nil, p2Token); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for P2 reading P1 private character, got %d", rec.Code)
	}
	if rec := doRequest(t, e, http.MethodGet, "/api/v1/characters/"+p1PubID, nil, p2Token); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for P2 reading P1 public character, got %d", rec.Code)
	}
	if rec := doRequest(t, e, http.MethodGet, "/api/v1/characters/"+p1PrivID, nil, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ADMIN reading P1 private character, got %d", rec.Code)
	}

	// PUT /characters/:id anti-IDOR checks
	if rec := doRequest(t, e, http.MethodPut, "/api/v1/characters/"+p1PubID, map[string]any{"level": 10}, p2Token); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for P2 updating P1 public character, got %d", rec.Code)
	}
	if rec := doRequest(t, e, http.MethodPut, "/api/v1/characters/"+p1PrivID, map[string]any{"level": 7}, p1Token); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for owner updating character, got %d", rec.Code)
	}
	if rec := doRequest(t, e, http.MethodPut, "/api/v1/characters/"+p1PrivID, map[string]any{"level": 8}, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ADMIN updating character, got %d", rec.Code)
	}

	// DELETE /characters/:id anti-IDOR checks
	if rec := doRequest(t, e, http.MethodDelete, "/api/v1/characters/"+p1PrivID, nil, p2Token); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for P2 deleting P1 character, got %d", rec.Code)
	}
	if rec := doRequest(t, e, http.MethodDelete, "/api/v1/characters/"+p1PrivID, nil, adminToken); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for ADMIN deleting character, got %d", rec.Code)
	}
}
