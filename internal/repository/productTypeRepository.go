package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type ProductTypeRepository struct {
	DB *gorm.DB
}

func (r *ProductTypeRepository) GetProductTypes() ([]models.ProductType, error) {
	var productTypes []models.ProductType
	if err := r.DB.Select("id", "name").Find(&productTypes).Error; err != nil {
		return nil, err
	}	
	return productTypes, nil
}


