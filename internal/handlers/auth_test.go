package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/dto/response"
	appmiddleware "github.com/jvbenetti/lorekeeper-backend.git/internal/middleware"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/repository"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const testJWTSecret = "0123456789abcdef0123456789abcdef"

type memoryUserStore struct {
	nextID  uint
	byID    map[uint]*models.User
	byEmail map[string]*models.User
}

func newMemoryUserStore() *memoryUserStore {
	return &memoryUserStore{
		nextID:  1,
		byID:    make(map[uint]*models.User),
		byEmail: make(map[string]*models.User),
	}
}

func (m *memoryUserStore) Create(user *models.User) error {
	normalized := strings.ToLower(strings.TrimSpace(user.Email))
	if _, exists := m.byEmail[normalized]; exists {
		return repository.ErrEmailAlreadyExists
	}
	cp := *user
	cp.ID = m.nextID
	cp.Email = normalized
	m.nextID++
	user.ID = cp.ID
	user.Email = cp.Email
	m.byID[cp.ID] = &cp
	m.byEmail[normalized] = &cp
	return nil
}

func (m *memoryUserStore) GetByEmail(email string) (*models.User, error) {
	u, ok := m.byEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *memoryUserStore) GetByID(id uint) (*models.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *u
	return &cp, nil
}

func setupAuthEnv(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", testJWTSecret)
	t.Setenv("JWT_ACCESS_TTL", "")
}

func newTestAuthServer(store *memoryUserStore) *echo.Echo {
	e := echo.New()
	h := &AuthHandler{Repo: store}
	api := e.Group("/api/v1")
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)

	authGroup := api.Group("")
	authGroup.Use(appmiddleware.AuthMiddleware(testJWTSecret))
	authGroup.GET("/auth/me", h.Me)

	adminGroup := authGroup.Group("")
	adminGroup.Use(appmiddleware.AdminOnlyMiddleware())
	adminGroup.GET("/admin-only-check", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	return e
}

func doRequest(t *testing.T, e *echo.Echo, method, path string, body any, bearerToken string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal body: %v", err)
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	if bearerToken != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+bearerToken)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestRegisterLoginAndMeFlow(t *testing.T) {
	setupAuthEnv(t)
	store := newMemoryUserStore()
	e := newTestAuthServer(store)

	// 1. Register player
	regRec := doRequest(t, e, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"name":     "Elara Moonwhisper",
		"email":    "Elara@Example.com",
		"password": "secret123",
	}, "")
	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", regRec.Code, regRec.Body.String())
	}

	var regResp response.AuthResponse
	if err := json.Unmarshal(regRec.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if regResp.Token == "" || regResp.TokenType != "Bearer" || regResp.ExpiresIn != 7*24*3600 {
		t.Fatalf("unexpected auth metadata: %+v", regResp)
	}
	if regResp.User.Role != models.RolePlayer || regResp.User.Email != "elara@example.com" {
		t.Fatalf("unexpected user response: %+v", regResp.User)
	}

	// Verify JWT claims include user_id, email, role
	claims := &appmiddleware.AuthClaims{}
	parsed, err := jwt.ParseWithClaims(regResp.Token, claims, func(token *jwt.Token) (any, error) {
		return []byte(testJWTSecret), nil
	})
	if err != nil || !parsed.Valid || claims.UserID != regResp.User.ID || claims.Email != "elara@example.com" || claims.Role != models.RolePlayer {
		t.Fatalf("unexpected JWT claims: err=%v claims=%+v", err, claims)
	}

	// 2. Duplicate email returns 409 Conflict
	dupRec := doRequest(t, e, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"name":     "Duplicate",
		"email":    "elara@example.com",
		"password": "secret123",
	}, "")
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict, got %d", dupRec.Code)
	}

	// 3. Login with wrong password returns 401
	badLogin := doRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "elara@example.com",
		"password": "wrongpassword",
	}, "")
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", badLogin.Code)
	}

	// 4. Login with valid credentials returns 200
	loginRec := doRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "elara@example.com",
		"password": "secret123",
	}, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", loginRec.Code, loginRec.Body.String())
	}

	// 5. GET /auth/me without token -> 401
	noTokMe := doRequest(t, e, http.MethodGet, "/api/v1/auth/me", nil, "")
	if noTokMe.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", noTokMe.Code)
	}

	// 6. GET /auth/me with valid token -> 200
	meRec := doRequest(t, e, http.MethodGet, "/api/v1/auth/me", nil, regResp.Token)
	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /auth/me, got %d: %s", meRec.Code, meRec.Body.String())
	}
	var meResp response.UserResponse
	if err := json.Unmarshal(meRec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode /auth/me response: %v", err)
	}
	if meResp.ID != regResp.User.ID || meResp.Email != "elara@example.com" || meResp.Role != models.RolePlayer {
		t.Fatalf("unexpected /auth/me payload: %+v", meResp)
	}
}

func TestRegisterValidationErrors(t *testing.T) {
	setupAuthEnv(t)
	store := newMemoryUserStore()
	e := newTestAuthServer(store)

	cases := []struct {
		name string
		body map[string]string
	}{
		{"invalid email", map[string]string{"name": "A", "email": "not-an-email", "password": "secret123"}},
		{"short password", map[string]string{"name": "A", "email": "a@example.com", "password": "12345"}},
		{"missing name", map[string]string{"name": "  ", "email": "a@example.com", "password": "secret123"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/auth/register", tc.body, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 Bad Request for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminOnlyMiddlewareEnforcesRole(t *testing.T) {
	setupAuthEnv(t)
	store := newMemoryUserStore()
	e := newTestAuthServer(store)

	// Seed an ADMIN and a PLAYER
	hash, _ := bcrypt.GenerateFromPassword([]byte("adminpass"), bcrypt.MinCost)
	_ = store.Create(&models.User{
		Name:         "Dungeon Master",
		Email:        "dm@lorekeeper.dev",
		PasswordHash: string(hash),
		Role:         models.RoleAdmin,
	})
	_ = store.Create(&models.User{
		Name:         "Normal Player",
		Email:        "player@lorekeeper.dev",
		PasswordHash: string(hash),
		Role:         models.RolePlayer,
	})

	playerLogin := doRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "player@lorekeeper.dev",
		"password": "adminpass",
	}, "")
	var playerAuth response.AuthResponse
	_ = json.Unmarshal(playerLogin.Body.Bytes(), &playerAuth)

	adminLogin := doRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "dm@lorekeeper.dev",
		"password": "adminpass",
	}, "")
	var adminAuth response.AuthResponse
	_ = json.Unmarshal(adminLogin.Body.Bytes(), &adminAuth)

	// PLAYER hitting admin route -> 403 Forbidden
	playerAdminRec := doRequest(t, e, http.MethodGet, "/api/v1/admin-only-check", nil, playerAuth.Token)
	if playerAdminRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for PLAYER, got %d: %s", playerAdminRec.Code, playerAdminRec.Body.String())
	}

	// ADMIN hitting admin route -> 200 OK
	adminRec := doRequest(t, e, http.MethodGet, "/api/v1/admin-only-check", nil, adminAuth.Token)
	if adminRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for ADMIN, got %d: %s", adminRec.Code, adminRec.Body.String())
	}
}
