package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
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
