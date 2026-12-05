package models

import "time"

type UserRole string

const (
	RolePlayer UserRole = "PLAYER"
	RoleAdmin  UserRole = "ADMIN"
)

func (r UserRole) IsValid() bool {
	switch r {
	case RolePlayer, RoleAdmin:
		return true
	}
	return false
}

// User represents an authenticated account (PLAYER or ADMIN).
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:255;not null" json:"name"`
	Email        string    `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         UserRole  `gorm:"size:20;not null;default:'PLAYER'" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
