package repository

import (
	"errors"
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

func (r *StoreTypeRepository) GetStoreTypeByID(id string) (*models.StoreType, error) {
	var st models.StoreType
	if err := r.DB.Select("id", "name").First(&st, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &st, nil
}

func (r *StoreTypeRepository) UpdateStoreType(id string, name string) error {
	result := r.DB.Model(&models.StoreType{}).Where("id = ?", id).Update("name", name)
	return result.Error
}

func (r *StoreTypeRepository) CreateStoreType(storeType *models.StoreType) error {
	return r.DB.Create(storeType).Error
}
