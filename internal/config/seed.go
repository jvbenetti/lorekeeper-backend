package config

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/jvbenetti/lorekeeper-backend.git/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedAdminUser ensures the Dungeon Master (ADMIN) account exists on startup
// whenever ADMIN_EMAIL and ADMIN_PASSWORD are provided in the environment.
func SeedAdminUser(db *gorm.DB) {
	adminEmail := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	adminName := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	if adminName == "" {
		adminName = "Dungeon Master"
	}

	if adminEmail == "" || adminPassword == "" {
		log.Println("Aviso: ADMIN_EMAIL ou ADMIN_PASSWORD não definidos; seed de admin ignorado.")
		return
	}

	var existing models.User
	err := db.Where("email = ?", adminEmail).First(&existing).Error
	if err == nil {
		if existing.Role != models.RoleAdmin {
			if updateErr := db.Model(&existing).Update("role", models.RoleAdmin).Error; updateErr != nil {
				log.Printf("ERRO ao promover conta admin (%s): %v", adminEmail, updateErr)
				return
			}
			log.Printf("👑 Conta %s promovida para ADMIN.", adminEmail)
		} else {
			log.Printf("👑 Conta ADMIN (%s) já existe.", adminEmail)
		}
		return
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("ERRO ao verificar conta ADMIN no seed: %v", err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("ERRO ao gerar hash da senha do ADMIN: %v", err)
		return
	}

	adminUser := models.User{
		Name:         adminName,
		Email:        adminEmail,
		PasswordHash: string(hash),
		Role:         models.RoleAdmin,
	}

	if err := db.Create(&adminUser).Error; err != nil {
		log.Printf("ERRO ao criar conta ADMIN (%s): %v", adminEmail, err)
		return
	}

	log.Printf("👑 Conta ADMIN criada com sucesso (%s).", adminEmail)
}
