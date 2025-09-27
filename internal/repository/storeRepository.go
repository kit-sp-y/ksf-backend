package repository

import (
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
	"gorm.io/gorm"
)

type StoreRepository struct {
	DB *gorm.DB
}

func (r *StoreRepository) GetStoresHaveBooth() ([]models.Store, error) {
	var stores []models.Store
	err := r.DB.
		Preload("Booth").
		Preload(("ProductType")).
		Preload("StoreType").
		Joins("JOIN booths ON booths.store_id = stores.id").
		Group("stores.id").
		Find(&stores).Error
	if err != nil {
		return nil, err
	}
	return stores, nil
}

func (r *StoreRepository) GetStoresNoBooth() ([]models.Store, error) {
	var stores []models.Store
	err := r.DB.
		Preload("Booth").
		Preload(("ProductType")).
		Preload("StoreType").
		Joins("LEFT JOIN booths ON booths.store_id = stores.id").
		Group("stores.id").
		Where("booths.id IS NULL").
		Find(&stores).Error
	if err != nil {
		return nil, err
	}
	return stores, nil
}

func (r *StoreRepository) CreateStore(store *models.Store) error {
	model, err := mappers.FromStoreToModel(store)
	if model == nil {
		return err
	}

	result := r.DB.Create(model)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *StoreRepository) FindStoreByName(name string) (*models.Store, error) {
	var store models.Store
	result := r.DB.Where("name = ?", name).First(&store)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &store, nil
}