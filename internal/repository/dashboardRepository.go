package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type ProductTypePercent struct {
	ProductType string  `json:"product_type"`
	Name        string  `json:"name"`
	Count       int     `json:"count"`
	Percent     float64 `json:"percent"`
}

type DashboardRepository struct {
	DB *gorm.DB
}

func (r *DashboardRepository) GetProductTypePercentPerStore() ([]ProductTypePercent, error) {
	var totalStore int64
	if err := r.DB.Model(&models.Store{}).Count(&totalStore).Error; err != nil {
		return nil, err
	}

	var results []struct {
		ProductTypeId string
		Name          string
		Count         int
	}
	err := r.DB.Table("stores").
		Select("stores.product_type_id, product_types.name, COUNT(*) as count").
		Joins("left join product_types on stores.product_type_id = product_types.id").
		Group("stores.product_type_id, product_types.name").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var percentResults []ProductTypePercent
	for _, r := range results {
		percent := 0.0
		if totalStore > 0 {
			percent = (float64(r.Count) / float64(totalStore)) * 100
		}
		percentResults = append(percentResults, ProductTypePercent{
			ProductType: r.ProductTypeId,
			Name:        r.Name,
			Count:       r.Count,
			Percent:     percent,
		})
	}
	return percentResults, nil
}
