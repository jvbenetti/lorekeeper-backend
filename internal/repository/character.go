package repository

import (
	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CharacterRepository manages D&D 5e characters in PostgreSQL.
type CharacterRepository struct {
	DB *gorm.DB
}

func (r *CharacterRepository) Create(character *models.Character) error {
	return r.DB.Create(character).Error
}

func (r *CharacterRepository) GetByID(id uint) (*models.Character, error) {
	var character models.Character
	if err := r.DB.First(&character, id).Error; err != nil {
		return nil, err
	}
	return &character, nil
}

func (r *CharacterRepository) GetAllByUserID(userID uint) ([]models.Character, error) {
	var characters []models.Character
	err := r.DB.Where("user_id = ?", userID).Order("updated_at DESC").Find(&characters).Error
	return characters, err
}

func (r *CharacterRepository) GetAll() ([]models.Character, error) {
	var characters []models.Character
	err := r.DB.Order("updated_at DESC").Find(&characters).Error
	return characters, err
}

func (r *CharacterRepository) Update(character *models.Character) error {
	return r.DB.Omit(clause.Associations).Save(character).Error
}

func (r *CharacterRepository) Delete(id uint) error {
	res := r.DB.Delete(&models.Character{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
