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

func (r *ProductTypeRepository) DeleteProductType(id string) error {
	result := r.DB.Delete(&models.ProductType{}, "id = ?", id)
	return result.Error
}

func (r *ProductTypeRepository) UpdateProductType(id string, name string) error {
	result := r.DB.Model(&models.ProductType{}).Where("id = ?", id).Update("name", name)
	return result.Error
}

func (r *ProductTypeRepository) CreateProductType(productType *models.ProductType) error {
	return r.DB.Create(productType).Error
}


