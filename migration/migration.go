package migration

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internals/models"
    "gorm.io/gorm"
    "log"
)

func AutoMigrate(db *gorm.DB) {
    if err := db.AutoMigrate(
        &models.Faculty{},
        &models.Department{},
        &models.StoreType{},
        &models.ProductType{},
        &models.Store{},
        &models.Booth{},
        &models.User{},
        &models.Product{},
        &models.Key{},
        &models.Notification{},
    ); err != nil {
        log.Fatalf("Error occurred while automigrating: %v", err)
    }
}