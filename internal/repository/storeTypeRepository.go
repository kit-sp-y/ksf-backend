package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type StoreTypeRepository struct {
	DB *gorm.DB
}

func (r *StoreTypeRepository) GetStoreTypes() ([]models.StoreType, error) {
	var storeTypes []models.StoreType
	if err := r.DB.Select("id", "name").Find(&storeTypes).Error; err != nil {
		return nil, err
	}
	return storeTypes, nil
}
