package routes

import (
	"github.com/jvbenetti/lorekeeper-backend.git/internal/handlers"
	"github.com/labstack/echo/v4"
)

// CharacterRoutes registers D&D 5e character sheet routes protected by AuthMiddleware.
func CharacterRoutes(authenticated *echo.Group, h *handlers.CharacterHandler) {
	authenticated.POST("/characters", h.Create)
	authenticated.GET("/characters", h.GetAll)
	authenticated.GET("/characters/:id", h.GetByID)
	authenticated.PUT("/characters/:id", h.Update)
	authenticated.DELETE("/characters/:id", h.Delete)
}
