package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type DepartmentRepository struct {
	DB *gorm.DB
}

func (r *DepartmentRepository) GetAllDepartments() ([]models.Department, error) {
	var departments []models.Department
	if err := r.DB.Select("id", "name", "department_code").Find(&departments).Error; err != nil {
		return nil, err
	}
	return departments, nil
}

func (r *DepartmentRepository) GetDepartmentsByFacultiesId(facultyId string) ([]models.Department, error) {
	var departments []models.Department
	if err := r.DB.
		Select("id", "name", "department_code").
		Where("faculties_id = ?", facultyId).
		Find(&departments).Error; err != nil {
		return nil, err
	}
	return departments, nil
}
