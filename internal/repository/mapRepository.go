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
