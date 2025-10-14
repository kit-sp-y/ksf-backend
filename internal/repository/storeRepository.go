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

func NewStoreRepository(db *gorm.DB) *StoreRepository {
	return &StoreRepository{
		DB: db,
	}
}

func (r *StoreRepository) GetStoresHaveBooth(storeTypes []string, productTypes []string) ([]models.Store, error) {
	var stores []models.Store
	db := r.DB.Preload("Booth").Preload("ProductType").Preload("StoreType")
	db = db.Joins("JOIN booths ON booths.store_id = stores.id").Group("stores.id")
	if len(productTypes) > 0 && len(storeTypes) > 0 {
		db = db.Where("product_type_id IN ? AND store_type_id IN ? AND is_suspended = ?", productTypes, storeTypes, false)
	} else if len(productTypes) > 0 {
		db = db.Where("product_type_id IN ? AND is_suspended = ?", productTypes, false)
	} else if len(storeTypes) > 0 {
		db = db.Where("store_type_id IN ? AND is_suspended = ?", storeTypes, false)
	} else {
		db = db.Where("is_suspended = ?", false)
	}
	err := db.Find(&stores).Error
	if err != nil {
		return nil, err
	}
	return stores, nil
}

func (r *StoreRepository) GetStoresNoBooth(storeTypes []string, productTypes []string) ([]models.Store, error) {
	var stores []models.Store
	db := r.DB.Preload("Booth").Preload("ProductType").Preload("StoreType")
	db = db.Joins("LEFT JOIN booths ON booths.store_id = stores.id").Group("stores.id").Where("booths.id IS NULL")
	if len(productTypes) > 0 && len(storeTypes) > 0 {
		db = db.Where("product_type_id IN ? AND store_type_id IN ? AND is_suspended = ?", productTypes, storeTypes, false)
	} else if len(productTypes) > 0 {
		db = db.Where("product_type_id IN ? AND is_suspended = ?", productTypes, false)
	} else if len(storeTypes) > 0 {
		db = db.Where("store_type_id IN ? AND is_suspended = ?", storeTypes, false)
	} else {
		db = db.Where("is_suspended = ?", false)
	}
	err := db.Find(&stores).Error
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

func (r *StoreRepository) GetStoreById(id string) (*models.Store, error) {
	var store models.Store
	result := r.DB.Preload("ProductType").Preload("StoreType").Preload("Booth").Where("id = ?", id).First(&store)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &store, nil
}

func (r *StoreRepository) FindStoreByName(name string) (*models.Store, error) {
	var store models.Store
	result := r.DB.Where("name = ?", name).First(&store)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &store, nil
}

func (r *StoreRepository) GetAllStores(storeTypes []string, productTypes []string, isSuspended *bool) ([]models.Store, error) {
	var stores []models.Store
	db := r.DB.Preload("Booth").Preload("ProductType").Preload("StoreType")

	if len(productTypes) > 0 && len(storeTypes) > 0 {
		if isSuspended != nil {
			db = db.Where("product_type_id IN ? AND store_type_id IN ? AND is_suspended = ?", productTypes, storeTypes, *isSuspended)
		} else {
			db = db.Where("product_type_id IN ? AND store_type_id IN ?", productTypes, storeTypes)
		}
	} else if len(productTypes) > 0 {
		if isSuspended != nil {
			db = db.Where("product_type_id IN ? AND is_suspended = ?", productTypes, *isSuspended)
		} else {
			db = db.Where("product_type_id IN ?", productTypes)
		}
	} else if len(storeTypes) > 0 {
		if isSuspended != nil {
			db = db.Where("store_type_id IN ? AND is_suspended = ?", storeTypes, *isSuspended)
		} else {
			db = db.Where("store_type_id IN ?", storeTypes)
		}
	} else if isSuspended != nil {
		db = db.Where("is_suspended = ?", *isSuspended)
	}

	err := db.Find(&stores).Error
	if err != nil {
		return nil, err
	}
	return stores, nil
}

func (r *StoreRepository) UpdateStoreSuspension(id string, isSuspended bool) error {
	result := r.DB.Model(&models.Store{}).Where("id = ?", id).Update("is_suspended", isSuspended)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *StoreRepository) UpdateStore(store *models.Store) error {
	updates := map[string]interface{}{}
	if store.Name != "" {
		updates["name"] = store.Name
	}
	if store.Description != "" {
		updates["description"] = store.Description
	}
	if store.ProductTypeId != nil && *store.ProductTypeId != "" {
		updates["product_type_id"] = *store.ProductTypeId
	}
	if store.StoreTypeId != nil && *store.StoreTypeId != "" {
		updates["store_type_id"] = *store.StoreTypeId
	}
	if store.Image != "" {
		updates["image"] = store.Image
	}
	updates["updated_at"] = store.UpdatedAt

	return r.DB.Model(&models.Store{}).Where("id = ?", store.Id).Updates(updates).Error
}


func (r *StoreRepository) UpdateStoreRandomed(id string, isRandomed bool) error {
	result := r.DB.Model(&models.Store{}).Where("id = ?", id).Update("is_randomed", isRandomed)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}