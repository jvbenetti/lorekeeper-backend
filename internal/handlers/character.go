package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jvbenetti/lorekeeper-backend.git/internal/dto/request"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/dto/response"
	appmiddleware "github.com/jvbenetti/lorekeeper-backend.git/internal/middleware"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	"github.com/labstack/echo/v4"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	maxShortFieldLength = 100
	minCharacterLevel   = 1
	maxCharacterLevel   = 20
)

// CharacterStore defines persistence operations required by CharacterHandler.
type CharacterStore interface {
	Create(character *models.Character) error
	GetByID(id uint) (*models.Character, error)
	GetAllByUserID(userID uint) ([]models.Character, error)
	GetAll() ([]models.Character, error)
	Update(character *models.Character) error
	Delete(id uint) error
}

type CharacterHandler struct {
	Repo CharacterStore
}

func validateSheetData(sheet *models.CharacterSheetData) error {
	if sheet.Exhaustion < 0 || sheet.Exhaustion > 6 {
		return errors.New("O campo 'exhaustion' deve estar entre 0 e 6")
	}
	if sheet.DeathSaves.Successes < 0 || sheet.DeathSaves.Successes > 3 ||
		sheet.DeathSaves.Failures < 0 || sheet.DeathSaves.Failures > 3 {
		return errors.New("Os campos de 'death_saves' devem estar entre 0 e 3")
	}
	if sheet.AttunementSlotsMax < 0 {
		return errors.New("O campo 'attunement_slots_max' não pode ser negativo")
	}
	if sheet.CarryingCapacityLb < 0 {
		return errors.New("O campo 'carrying_capacity_lb' não pode ser negativo")
	}
	if sheet.OrganizationSymbolURL != "" {
		validURL, err := request.ValidateImageURL(sheet.OrganizationSymbolURL)
		if err != nil {
			return errors.New(strings.ReplaceAll(err.Error(), "'image_url'", "'organization_symbol_url'"))
		}
		sheet.OrganizationSymbolURL = validURL
	}
	for _, mc := range sheet.Multiclass {
		if err := validateLevel(mc.Level); err != nil {
			return errors.New("Cada classe em 'multiclass' deve ter 'level' entre 1 e 20")
		}
	}
	if sheet.Spellcasting != nil {
		if sheet.Spellcasting.PactMagic != nil {
			pm := sheet.Spellcasting.PactMagic
			if pm.SlotLevel < 0 || pm.SlotLevel > 9 || pm.Total < 0 || pm.Used < 0 {
				return errors.New("Os campos de 'pact_magic' possuem valores inválidos")
			}
		}
		for _, sp := range sheet.Spellcasting.Spells {
			if sp.Level < 0 || sp.Level > 9 {
				return errors.New("O campo 'level' de cada magia deve estar entre 0 e 9")
			}
		}
	}
	return nil
}

func parseAndSanitizeSheetData(raw json.RawMessage) (datatypes.JSON, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}

	var sheet models.CharacterSheetData
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&sheet); err != nil {
		return nil, errors.New("O formato da ficha (sheet_data) está incorreto")
	}

	if err := validateSheetData(&sheet); err != nil {
		return nil, err
	}

	cleanBytes, err := json.Marshal(sheet)
	if err != nil {
		return nil, errors.New("O formato da ficha (sheet_data) está incorreto")
	}
	return datatypes.JSON(cleanBytes), nil
}

func marshalDefaultSheetData(level int) (datatypes.JSON, error) {
	defaultSheet := models.DefaultCharacterSheetData(level)
	b, err := json.Marshal(defaultSheet)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(b), nil
}

func validateShortField(fieldName, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > maxShortFieldLength {
		return "", errors.New("O campo '" + fieldName + "' deve ter no máximo 100 caracteres")
	}
	return trimmed, nil
}

func validateLevel(level int) error {
	if level < minCharacterLevel || level > maxCharacterLevel {
		return errors.New("O campo 'level' deve estar entre 1 e 20")
	}
	return nil
}

func toCharacterResponse(ch *models.Character) response.CharacterResponse {
	return response.CharacterResponse{
		ID:        ch.ID,
		UserID:    ch.UserID,
		Name:      ch.Name,
		Class:     ch.Class,
		Subclass:  ch.Subclass,
		Race:      ch.Race,
		Level:     ch.Level,
		AvatarURL: ch.AvatarURL,
		IsPublic:  ch.IsPublic,
		SheetData: ch.SheetData,
		CreatedAt: ch.CreatedAt,
		UpdatedAt: ch.UpdatedAt,
	}
}

func toCharacterSummary(ch models.Character) response.CharacterSummaryResponse {
	return response.CharacterSummaryResponse{
		ID:        ch.ID,
		UserID:    ch.UserID,
		Name:      ch.Name,
		Class:     ch.Class,
		Subclass:  ch.Subclass,
		Race:      ch.Race,
		Level:     ch.Level,
		AvatarURL: ch.AvatarURL,
		IsPublic:  ch.IsPublic,
		CreatedAt: ch.CreatedAt,
		UpdatedAt: ch.UpdatedAt,
	}
}

// Create handles POST /api/v1/characters. UserID is strictly taken from JWT context.
func (h *CharacterHandler) Create(c echo.Context) error {
	userID, ok := appmiddleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido, ausente ou expirado"})
	}

	var req request.CreateCharacterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Formato de dados inválido"})
	}

	name, err := request.ValidateName(req.Name)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	class, err := validateShortField("class", req.Class)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	subclass, err := validateShortField("subclass", req.Subclass)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	race, err := validateShortField("race", req.Race)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	level := minCharacterLevel
	if req.Level != nil {
		if err := validateLevel(*req.Level); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		level = *req.Level
	}

	avatarURL, err := request.ValidateImageURL(req.AvatarURL)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": strings.ReplaceAll(err.Error(), "'image_url'", "'avatar_url'")})
	}

	cleanSheet, err := parseAndSanitizeSheetData(req.SheetData)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if len(cleanSheet) == 0 {
		cleanSheet, err = marshalDefaultSheetData(level)
		if err != nil {
			c.Logger().Errorf("Erro ao inicializar ficha padrão: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao inicializar ficha do personagem"})
		}
	}

	character := models.Character{
		UserID:    userID,
		Name:      name,
		Class:     class,
		Subclass:  subclass,
		Race:      race,
		Level:     level,
		AvatarURL: avatarURL,
		IsPublic:  req.IsPublic,
		SheetData: cleanSheet,
	}

	if err := h.Repo.Create(&character); err != nil {
		c.Logger().Errorf("Erro ao salvar personagem: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao salvar personagem"})
	}

	return c.JSON(http.StatusCreated, toCharacterResponse(&character))
}

// GetAll handles GET /api/v1/characters.
// Regular users see their own characters; ADMIN with ?all=true sees all characters.
func (h *CharacterHandler) GetAll(c echo.Context) error {
	userID, ok := appmiddleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido, ausente ou expirado"})
	}
	role, _ := appmiddleware.GetUserRole(c)

	var (
		characters []models.Character
		err        error
	)

	if role == models.RoleAdmin && strings.EqualFold(strings.TrimSpace(c.QueryParam("all")), "true") {
		characters, err = h.Repo.GetAll()
	} else {
		characters, err = h.Repo.GetAllByUserID(userID)
	}
	if err != nil {
		c.Logger().Errorf("Erro ao listar personagens: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao buscar personagens"})
	}

	resp := make([]response.CharacterSummaryResponse, 0, len(characters))
	for _, ch := range characters {
		resp = append(resp, toCharacterSummary(ch))
	}

	return c.JSON(http.StatusOK, resp)
}

// GetByID handles GET /api/v1/characters/:id with anti-IDOR protection.
func (h *CharacterHandler) GetByID(c echo.Context) error {
	userID, ok := appmiddleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido, ausente ou expirado"})
	}
	role, _ := appmiddleware.GetUserRole(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID deve ser um número válido"})
	}

	character, err := h.Repo.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Personagem não encontrado"})
		}
		c.Logger().Errorf("Erro ao buscar personagem %d: %v", id, err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro interno ao buscar personagem"})
	}

	if character.UserID != userID && !character.IsPublic && role != models.RoleAdmin {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Você não tem permissão para visualizar este personagem"})
	}

	return c.JSON(http.StatusOK, toCharacterResponse(character))
}

// Update handles PUT /api/v1/characters/:id with anti-IDOR protection.
func (h *CharacterHandler) Update(c echo.Context) error {
	userID, ok := appmiddleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido, ausente ou expirado"})
	}
	role, _ := appmiddleware.GetUserRole(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID deve ser um número válido"})
	}

	character, err := h.Repo.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Personagem não encontrado"})
		}
		c.Logger().Errorf("Erro ao buscar personagem %d para atualização: %v", id, err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro interno ao buscar personagem"})
	}

	if character.UserID != userID && role != models.RoleAdmin {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Você não tem permissão para editar este personagem"})
	}

	var req request.UpdateCharacterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Formato de dados inválido"})
	}

	if req.Name != nil {
		name, err := request.ValidateName(*req.Name)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		character.Name = name
	}

	if req.Class != nil {
		class, err := validateShortField("class", *req.Class)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		character.Class = class
	}

	if req.Subclass != nil {
		subclass, err := validateShortField("subclass", *req.Subclass)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		character.Subclass = subclass
	}

	if req.Race != nil {
		race, err := validateShortField("race", *req.Race)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		character.Race = race
	}

	if req.Level != nil {
		if err := validateLevel(*req.Level); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		character.Level = *req.Level
	}

	if req.AvatarURL != nil {
		avatarURL, err := request.ValidateImageURL(*req.AvatarURL)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": strings.ReplaceAll(err.Error(), "'image_url'", "'avatar_url'")})
		}
		character.AvatarURL = avatarURL
	}

	if req.IsPublic != nil {
		character.IsPublic = *req.IsPublic
	}

	if len(req.SheetData) > 0 {
		cleanSheet, err := parseAndSanitizeSheetData(req.SheetData)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		character.SheetData = cleanSheet
	}

	if err := h.Repo.Update(character); err != nil {
		c.Logger().Errorf("Erro ao atualizar personagem %d: %v", id, err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao atualizar personagem"})
	}

	return c.JSON(http.StatusOK, toCharacterResponse(character))
}

// Delete handles DELETE /api/v1/characters/:id with anti-IDOR protection.
func (h *CharacterHandler) Delete(c echo.Context) error {
	userID, ok := appmiddleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido, ausente ou expirado"})
	}
	role, _ := appmiddleware.GetUserRole(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID deve ser um número válido"})
	}

	character, err := h.Repo.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Personagem não encontrado"})
		}
		c.Logger().Errorf("Erro ao buscar personagem %d para remoção: %v", id, err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro interno ao buscar personagem"})
	}

	if character.UserID != userID && role != models.RoleAdmin {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Você não tem permissão para remover este personagem"})
	}

	if err := h.Repo.Delete(uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Personagem não encontrado"})
		}
		c.Logger().Errorf("Erro ao deletar personagem %d: %v", id, err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao deletar personagem"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Personagem removido com sucesso"})
}
