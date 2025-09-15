package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type FacultiesRepository struct {
	DB *gorm.DB
}

func (r *FacultiesRepository) GetFaculties() ([]models.Faculties, error) {
	var faculties []models.Faculties
	if err := r.DB.Select("Id", "Name", "FacultiesCode").Find(&faculties).Error; err != nil {
		return nil, err
	}
	return faculties, nil
}
