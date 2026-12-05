package middleware

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

const (
	JWTIssuer        = "lorekeeper-api"
	ContextKeyUserID = "user_id"
	ContextKeyEmail  = "email"
	ContextKeyRole   = "role"
)

// AuthClaims holds the stateless JWT payload for Lorekeeper authentication.
type AuthClaims struct {
	UserID uint            `json:"user_id"`
	Email  string          `json:"email"`
	Role   models.UserRole `json:"role"`
	jwt.RegisteredClaims
}

// AuthMiddleware validates the Bearer HS256 JWT and injects user_id, email, and role into the Echo context.
func AuthMiddleware(jwtSecret string) echo.MiddlewareFunc {
	jwtMW := echojwt.WithConfig(echojwt.Config{
		SigningKey:    []byte(jwtSecret),
		SigningMethod: "HS256",
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(AuthClaims)
		},
		ErrorHandler: func(c echo.Context, err error) error {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"error": "Token inválido, ausente ou expirado",
			})
		},
	})

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return jwtMW(func(c echo.Context) error {
			token, ok := c.Get("user").(*jwt.Token)
			if !ok || !token.Valid {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Token inválido, ausente ou expirado",
				})
			}

			claims, ok := token.Claims.(*AuthClaims)
			if !ok || claims.UserID == 0 || claims.Email == "" || !claims.Role.IsValid() || claims.Issuer != JWTIssuer {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Token inválido, ausente ou expirado",
				})
			}

			c.Set(ContextKeyUserID, claims.UserID)
			c.Set(ContextKeyEmail, claims.Email)
			c.Set(ContextKeyRole, claims.Role)

			return next(c)
		})
	}
}

// AdminOnlyMiddleware runs after AuthMiddleware and restricts access to ADMIN accounts.
func AdminOnlyMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, ok := GetUserRole(c)
			if !ok || role != models.RoleAdmin {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "Acesso restrito a administradores",
				})
			}
			return next(c)
		}
	}
}

func GetUserID(c echo.Context) (uint, bool) {
	val, ok := c.Get(ContextKeyUserID).(uint)
	return val, ok && val > 0
}

func GetUserEmail(c echo.Context) (string, bool) {
	val, ok := c.Get(ContextKeyEmail).(string)
	return val, ok && val != ""
}

func GetUserRole(c echo.Context) (models.UserRole, bool) {
	val, ok := c.Get(ContextKeyRole).(models.UserRole)
	return val, ok && val.IsValid()
}
