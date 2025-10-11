package migration

import (
	"log"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) {
	if err := db.AutoMigrate(
		&models.Faculties{},
		&models.Department{},
		&models.StoreType{},
		&models.ProductType{},
		&models.Store{},
		&models.Booth{},
		&models.User{},
		&models.Product{},
		&models.Key{},
		&models.Notification{},
		&models.TokenBlacklist{},
		&models.Map{},
	); err != nil {
		log.Fatalf("Error occurred while automigrating: %v", err)
	}
}
