package routes

import (
	"net/http"
	"time"

	"github.com/jvbenetti/lorekeeper-backend.git/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

// AuthRoutes registers /auth endpoints with brute-force protection on public routes.
func AuthRoutes(public *echo.Group, authenticated *echo.Group, h *handlers.AuthHandler) {
	authLimiter := middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Every(12 * time.Second), // 5 req/min sustained
				Burst:     5,
				ExpiresIn: 5 * time.Minute,
			},
		),
		IdentifierExtractor: func(ctx echo.Context) (string, error) {
			return ctx.RealIP(), nil
		},
		DenyHandler: func(context echo.Context, identifier string, err error) error {
			return context.JSON(http.StatusTooManyRequests, map[string]string{
				"error": "Muitas tentativas de autenticação. Aguarde um momento e tente novamente.",
			})
		},
	})

	public.POST("/auth/register", h.Register, authLimiter)
	public.POST("/auth/login", h.Login, authLimiter)

	authenticated.GET("/auth/me", h.Me)
}
