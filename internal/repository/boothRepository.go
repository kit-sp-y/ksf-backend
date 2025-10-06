package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
	"strconv"
	"strings"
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
	err := r.DB.Preload("Store").Find(&booths).Error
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
