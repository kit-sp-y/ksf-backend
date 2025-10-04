package repository

import (
	"errors"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type FacultiesRepository struct {
	DB *gorm.DB
}

func NewFacultiesRepository(db *gorm.DB) *FacultiesRepository {
	return &FacultiesRepository{
		DB: db,
	}
}

func (r *FacultiesRepository) GetFacultiesById(id string) (*models.Faculties, error) {
	var faculties models.Faculties
	err := r.DB.Where("id = ?", id).First(&faculties).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &faculties, nil
}

func (r *FacultiesRepository) FindFacultiesByFacultiesCode(code string) (*models.Faculties, error) {
	var faculties models.Faculties
	err := r.DB.Where("faculties_code = ?", code).First(&faculties).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &faculties, nil
}

func (r *FacultiesRepository) FindFacultiesByName(name string) (*models.Faculties, error) {
	var faculties models.Faculties
	err := r.DB.Where("name = ?", name).First(&faculties).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &faculties, nil
}

func (r *FacultiesRepository) GetFaculties() ([]models.Faculties, error) {
	var faculties []models.Faculties
	if err := r.DB.Select("id, name, faculties_code").Find(&faculties).Error; err != nil {
		return nil, err
	}
	return faculties, nil
}
func (r *FacultiesRepository) FindFacultiesById(id string) (*models.Faculties, error) {
	var faculties models.Faculties
	err := r.DB.Where("id = ?", id).First(&faculties).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &faculties, nil
}

func (r *FacultiesRepository) CreateFaculties(faculties *models.Faculties) error {
	existingCode, err := r.FindFacultiesByFacultiesCode(faculties.FacultiesCode)
	if err != nil {
		return err
	}
	if existingCode != nil {
		return errors.New("faculties_code already exists")
	}

	existingName, err := r.FindFacultiesByName(faculties.Name)
	if err != nil {
		return err
	}
	if existingName != nil {
		return errors.New("faculties name already exists")
	}

	return r.DB.Create(faculties).Error
}

func (r *FacultiesRepository) EditFaculties(faculties *models.Faculties) error {
	existingCode, err := r.FindFacultiesByFacultiesCode(faculties.FacultiesCode)
	if err != nil {
		return err
	}
	if existingCode != nil && existingCode.Id != faculties.Id {
		return errors.New("faculties_code already exists")
	}
	existingName, err := r.FindFacultiesByName(faculties.Name)
	if err != nil {
		return err
	}
	if existingName != nil && existingName.Id != faculties.Id {
		return errors.New("faculties name already exists")
	}

	return r.DB.Save(faculties).Error
}
