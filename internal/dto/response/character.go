package response

import (
	"time"

	"gorm.io/datatypes"
)

type CharacterSummaryResponse struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Name      string    `json:"name"`
	Class     string    `json:"class"`
	Subclass  string    `json:"subclass"`
	Race      string    `json:"race"`
	Level     int       `json:"level"`
	AvatarURL string    `json:"avatar_url"`
	IsPublic  bool      `json:"is_public"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CharacterResponse struct {
	ID        uint           `json:"id"`
	UserID    uint           `json:"user_id"`
	Name      string         `json:"name"`
	Class     string         `json:"class"`
	Subclass  string         `json:"subclass"`
	Race      string         `json:"race"`
	Level     int            `json:"level"`
	AvatarURL string         `json:"avatar_url"`
	IsPublic  bool           `json:"is_public"`
	SheetData datatypes.JSON `json:"sheet_data"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
