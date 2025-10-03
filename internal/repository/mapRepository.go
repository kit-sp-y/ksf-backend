package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type MapRepository struct {
	db *gorm.DB
}

func NewMapRepository(db *gorm.DB) *MapRepository {
	return &MapRepository{
		db: db,
	}
}

func (r *MapRepository) GetMaps() ([]models.Map, error) {
	var maps []models.Map
	if err := r.db.Select("id,title,image").Find(&maps).Error; err != nil {
		return nil, err
	}
	return maps, nil
}

func (r *MapRepository) CreateMap(m *models.Map) error {
	return r.db.Create(m).Error
}

func (r *MapRepository) UpdateMap(m *models.Map) error {
	return r.db.Save(m).Error
}

func (r *MapRepository) DeleteAllMaps() error {
	return r.db.Unscoped().Where("1 = 1").Delete(&models.Map{}).Error
}

func (r *MapRepository) DeleteMapById(id string) error {
	return r.db.Unscoped().Delete(&models.Map{}, "id = ?", id).Error
}

func (r *MapRepository) FindMapById(id string) (*models.Map, error) {
	var m models.Map
	err := r.db.Where("id = ?", id).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}
