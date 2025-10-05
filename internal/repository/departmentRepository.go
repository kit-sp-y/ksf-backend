package repository

import (
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type DepartmentRepository struct {
	DB *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{
		DB: db,
	}

}

func (r *DepartmentRepository) FindDepartmentById(id string) (*models.Department, error) {
	var department models.Department
	err := r.DB.Where("id = ?", id).First(&department).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &department, nil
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

func (r *DepartmentRepository) FindDepartmentByName(name string) (*models.Department, error) {
	var department models.Department
	err := r.DB.Where("name = ?", name).First(&department).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &department, nil
}
func (r *DepartmentRepository) FindDepartmentByDepartmentCode(departmentCode string) (*models.Department, error) {
	var department models.Department
	err := r.DB.Where("department_code = ?", departmentCode).First(&department).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &department, nil
}

func (r *DepartmentRepository) CreateDepartment(department *models.Department) error {
	existingName, err := r.FindDepartmentByName(department.Name)
	if err != nil {
		return err
	}
	if existingName != nil {
		return errors.New("department name already exists")
	}

	existingCode, err := r.FindDepartmentByDepartmentCode(department.DepartmentCode)
	if err != nil {
		return err
	}
	if existingCode != nil {
		return errors.New("department code already exists")
	}

	return r.DB.Create(department).Error
}

func (r *DepartmentRepository) UpdateDepartment(department *models.Department) error {
	var old models.Department
	if err := r.DB.Where("id = ?", department.Id).First(&old).Error; err != nil {
		return err
	}

	if department.Name != old.Name {
		existingName, err := r.FindDepartmentByName(department.Name)
		if err != nil {
			return err
		}
		if existingName != nil && existingName.Id != department.Id {
			return errors.New("department name already exists")
		}
	}
	if department.DepartmentCode != old.DepartmentCode {
		existingCode, err := r.FindDepartmentByDepartmentCode(department.DepartmentCode)
		if err != nil {
			return err
		}
		if existingCode != nil && existingCode.Id != department.Id {
			return errors.New("department code already exists")
		}
	}

	return r.DB.Model(&models.Department{}).Where("id = ?", department.Id).Updates(map[string]interface{}{
		"name":            department.Name,
		"department_code": department.DepartmentCode,
		"faculties_id":    department.FacultiesID,
	}).Error
}
