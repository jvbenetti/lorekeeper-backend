package models

import (
	"time"

	"gorm.io/datatypes"
)

// Character represents a D&D 5e character sheet owned by a User.
type Character struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"index;not null" json:"user_id"`
	User      User           `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Name      string         `gorm:"size:255;not null" json:"name"`
	Class     string         `gorm:"size:100" json:"class"`
	Subclass  string         `gorm:"size:100" json:"subclass"`
	Race      string         `gorm:"size:100" json:"race"`
	Level     int            `gorm:"not null;default:1" json:"level"`
	AvatarURL string         `gorm:"size:500" json:"avatar_url"`
	IsPublic  bool           `gorm:"not null;default:false" json:"is_public"`
	SheetData datatypes.JSON `gorm:"type:jsonb" json:"sheet_data"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
