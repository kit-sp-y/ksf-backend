package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

// KeyRepositoryInterface - Interface สำหรับ Repository Pattern
// ทำให้สามารถ mock หรือเปลี่ยน implementation ได้ง่าย
type KeyRepositoryInterface interface {
	GetKeys() ([]models.Key, error)
	GetKeysUseAndNotUse() (used []models.Key, notUsed []models.Key, err error)
	CreateKey(key *models.Key) error
	DeleteAllKeys() error
	DeleteKeyById(id string) error
	FindKey(key string) (*models.Key, error)
	ChangeKeyUsage(key string, storeID string) error
	GetLastKey(pattern string) (*models.Key, error)
}

type KeyRepository struct {
	DB *gorm.DB
}

// NewKeyRepository - Factory Method สำหรับสร้าง KeyRepository
func NewKeyRepository(db *gorm.DB) KeyRepositoryInterface {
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

func (r *KeyRepository) FindKey(key string) (*models.Key, error) {
	var modelKey models.Key
	err := r.DB.Where("value = ?", key).First(&modelKey).Error
	if err != nil {
		return nil, err
	}
	return &modelKey, nil
}

func (r *KeyRepository) ChangeKeyUsage(key string, storeID string) error {
	return r.DB.Model(&models.Key{}).Where("value = ?", key).Updates(map[string]interface{}{
		"is_used":            true,
		"is_use_by_store_id": storeID,
	}).Error
}

// GetLastKey - เพิ่มเมธอดใหม่สำหรับดึง key ล่าสุดตาม pattern
func (r *KeyRepository) GetLastKey(pattern string) (*models.Key, error) {
	var lastKey models.Key
	err := r.DB.
		Select("value").
		Order("value DESC").
		Where("value LIKE ?", pattern).
		First(&lastKey).Error
	if err != nil {
		return nil, err
	}
	return &lastKey, nil
}
