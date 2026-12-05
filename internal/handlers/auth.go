package handlers

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/dto/request"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/dto/response"
	appmiddleware "github.com/jvbenetti/lorekeeper-backend.git/internal/middleware"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/repository"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	defaultAccessTokenTTL = 168 * time.Hour // 7 days
	minPasswordLength     = 6
	maxPasswordBytes      = 72 // bcrypt limit
	maxEmailLength        = 255
)

// UserStore defines persistence operations required by AuthHandler.
type UserStore interface {
	Create(user *models.User) error
	GetByEmail(email string) (*models.User, error)
	GetByID(id uint) (*models.User, error)
}

type AuthHandler struct {
	Repo UserStore
}

func getAccessTokenTTL() time.Duration {
	raw := strings.TrimSpace(os.Getenv("JWT_ACCESS_TTL"))
	if raw == "" {
		return defaultAccessTokenTTL
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		log.Printf("AVISO: JWT_ACCESS_TTL inválido (%q). Usando padrão %s.", raw, defaultAccessTokenTTL)
		return defaultAccessTokenTTL
	}
	return parsed
}

func normalizeAndValidateEmail(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return "", errors.New("O campo 'email' é obrigatório")
	}
	if len(trimmed) > maxEmailLength {
		return "", errors.New("O campo 'email' deve ter no máximo 255 caracteres")
	}
	parsed, err := mail.ParseAddress(trimmed)
	if err != nil || parsed.Address != trimmed || !strings.Contains(trimmed, "@") {
		return "", errors.New("Informe um endereço de e-mail válido")
	}
	parts := strings.Split(trimmed, "@")
	if len(parts) != 2 || parts[0] == "" || !strings.Contains(parts[1], ".") {
		return "", errors.New("Informe um endereço de e-mail válido")
	}
	return trimmed, nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLength {
		return errors.New("A senha deve ter no mínimo 6 caracteres")
	}
	if len(password) > maxPasswordBytes {
		return errors.New("A senha deve ter no máximo 72 bytes")
	}
	return nil
}

func generateAuthResponse(user *models.User, jwtSecret string) (*response.AuthResponse, error) {
	ttl := getAccessTokenTTL()
	now := time.Now()

	claims := &appmiddleware.AuthClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    appmiddleware.JWTIssuer,
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(jwtSecret))
	if err != nil {
		return nil, err
	}

	return &response.AuthResponse{
		Token:     signed,
		TokenType: "Bearer",
		ExpiresIn: int64(ttl.Seconds()),
		User: response.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	}, nil
}

// Register cria uma nova conta de jogador (role PLAYER) e retorna o JWT stateless.
func (h *AuthHandler) Register(c echo.Context) error {
	var req request.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Requisição inválida"})
	}

	name, err := request.ValidateName(req.Name)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	email, err := normalizeAndValidateEmail(req.Email)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := validatePassword(req.Password); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "JWT_SECRET não configurado no servidor"})
	}

	if _, err := h.Repo.GetByEmail(email); err == nil {
		return c.JSON(http.StatusConflict, map[string]string{"error": "Este e-mail já está em uso"})
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.Logger().Errorf("Erro ao verificar unicidade de e-mail: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao registrar usuário"})
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.Logger().Errorf("Erro ao gerar hash da senha: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao registrar usuário"})
	}

	user := &models.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
		Role:         models.RolePlayer,
	}

	if err := h.Repo.Create(user); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Este e-mail já está em uso"})
		}
		c.Logger().Errorf("Erro ao salvar usuário: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao registrar usuário"})
	}

	authResp, err := generateAuthResponse(user, jwtSecret)
	if err != nil {
		c.Logger().Errorf("Erro ao gerar token JWT no registro: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao gerar token"})
	}

	return c.JSON(http.StatusCreated, authResp)
}

// Login autentica o usuário por e-mail e senha e retorna o JWT stateless.
func (h *AuthHandler) Login(c echo.Context) error {
	var req request.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Requisição inválida"})
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "E-mail e senha são obrigatórios"})
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "JWT_SECRET não configurado no servidor"})
	}

	user, err := h.Repo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "E-mail ou senha inválidos"})
		}
		c.Logger().Errorf("Erro ao buscar usuário por e-mail: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao autenticar usuário"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "E-mail ou senha inválidos"})
	}

	authResp, err := generateAuthResponse(user, jwtSecret)
	if err != nil {
		c.Logger().Errorf("Erro ao gerar token JWT no login: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao gerar token"})
	}

	return c.JSON(http.StatusOK, authResp)
}

// Me retorna os dados do usuário autenticado extraído do contexto JWT.
func (h *AuthHandler) Me(c echo.Context) error {
	userID, ok := appmiddleware.GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido, ausente ou expirado"})
	}

	user, err := h.Repo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Usuário não encontrado"})
		}
		c.Logger().Errorf("Erro ao buscar usuário %d em /auth/me: %v", userID, err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Erro ao buscar dados do usuário"})
	}

	return c.JSON(http.StatusOK, response.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	})
}
