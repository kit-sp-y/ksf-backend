package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func (r *ProductRepository) GetProductsByStoreId(storeId string) ([]models.Product, error) {
	var products []models.Product
	err := r.DB.Preload("Store").Preload("Store.StoreType").Preload("Store.ProductType").
		Where("store_id = ?", storeId).Select("id, name, description, price, image_url, store_id").Find(&products).Error
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepository) GetProductById(id string) (*models.Product, error) {
	var product models.Product
	err := r.DB.Preload("Store").Preload("Store.StoreType").Preload("Store.ProductType").
		Where("id = ?", id).First(&product).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) CreateProduct(product *models.Product) error {
	return r.DB.Create(product).Error
}

func (r *ProductRepository) UpdateProduct(product *models.Product) error {
	return r.DB.Save(product).Error
}

func (r *ProductRepository) DeleteProduct(id string) error {
	return r.DB.Unscoped().Delete(&models.Product{}, "id = ?", id).Error
}