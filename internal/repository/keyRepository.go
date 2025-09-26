package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type KeyRepository struct {
	DB *gorm.DB
}

func NewKeyRepository(db *gorm.DB) *KeyRepository {
	return &KeyRepository{
		DB: db,
	}
}

func (r *KeyRepository) GetKeys() ([]models.Key, error) {
	var keys []models.Key
	if err := r.DB.
		Select("id, value, is_used, is_use_by_store_id").
		Preload("Store").
		Find(&keys).Error; err != nil {
		return nil, err
	}
	return keys, nil
}
func (r *KeyRepository) GetKeysUseAndNotUse() (used []models.Key, notUsed []models.Key, err error) {
	if err1 := r.DB.
		Select("id, value, is_used, is_use_by_store_id").
		Preload("Store").
		Where("is_used = ?", true).
		Find(&used).Error; err1 != nil {
		return nil, nil, err1
	}
	if err2 := r.DB.
		Select("id, value, is_used, is_use_by_store_id").
		Preload("Store").
		Where("is_used = ?", false).
		Find(&notUsed).Error; err2 != nil {
		return nil, nil, err2
	}
	return used, notUsed, nil
}

func (r *KeyRepository) CreateKey(key *models.Key) error {
	return r.DB.Create(key).Error
}

func (r *KeyRepository) DeleteAllKeys() error {
	return r.DB.Unscoped().Where("1 = 1").Delete(&models.Key{}).Error
}

func (r *KeyRepository) DeleteKeyById(id string) error {
	return r.DB.Unscoped().Delete(&models.Key{}, "id = ?", id).Error
}
