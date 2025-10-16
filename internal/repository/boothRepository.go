package repository

import (
	"time"
	"strconv"
	"strings"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type BoothRepository struct {
	DB *gorm.DB
}

func NewBoothRepository(db *gorm.DB) *BoothRepository {
	return &BoothRepository{DB: db}
}

func (r *BoothRepository) DeleteAllBooths() error {
	return r.DB.Unscoped().Where("1 = 1").Delete(&models.Booth{}).Error
}

func (r *BoothRepository) CreateBooth(booth *models.Booth) error {
	return r.DB.Create(booth).Error
}

func (r *BoothRepository) GetAllBooths() ([]models.Booth, error) {
    var booths []models.Booth
    err := r.DB.
        Preload("Store", func(db *gorm.DB) *gorm.DB {
            return db.Select("id", "name")
        }).
        Order("name ASC").
        Find(&booths).Error

    return booths, err
}

func (r *BoothRepository) GetMaxBoothNumber() (int, error) {
	var booths []models.Booth
	if err := r.DB.Select("name").Find(&booths).Error; err != nil {
		return 0, err
	}

	maxNum := 0
	for _, booth := range booths {
		name := booth.Name
		name = strings.TrimPrefix(name, "M-")
		name = strings.TrimPrefix(name, "M")

		num, err := strconv.Atoi(name)
		if err == nil {
			if num > maxNum {
				maxNum = num
			}
		}
	}
	return maxNum, nil
}

func (r *BoothRepository) GetBoothById(id string) (*models.Booth, error) {
	var booth models.Booth
	err := r.DB.Preload("Store").Where("id = ?", id).First(&booth).Error
	if err != nil {
		return nil, err
	}
	return &booth, nil
}

func (r *BoothRepository) UpdateBooth(booth *models.Booth) error {
	return r.DB.Model(&models.Booth{}).Where("id = ?", booth.Id).Updates(map[string]interface{}{
		"name":       booth.Name,
		"status":     booth.Status,
		"store_id":   booth.StoreId,
		"updated_at": booth.UpdatedAt,
	}).Error
}

func (r *BoothRepository) GetPendingBoothsOlderThan(days int) ([]models.Booth, error) {
	var booths []models.Booth
	threshold := time.Now().AddDate(0, 0, -days)
	err := r.DB.Preload("Store").
		Where("status = ? AND updated_at < ?", models.Pending, threshold).
		Find(&booths).Error
	return booths, err
}

func (r *BoothRepository) GetPendingBoothsOlderThanMinutes(minutes int) ([]models.Booth, error) {
	var booths []models.Booth
	threshold := time.Now().Add(-time.Duration(minutes) * time.Minute)
	err := r.DB.Preload("Store").
		Where("status = ? AND updated_at < ?", models.Pending, threshold).
		Find(&booths).Error
	return booths, err
}

func (r *BoothRepository) GetBoothsByStoreId(storeId string) ([]models.Booth, error) {
	var booths []models.Booth
	err := r.DB.Preload("Store").Where("store_id = ?", storeId).Find(&booths).Error
	return booths, err
}
