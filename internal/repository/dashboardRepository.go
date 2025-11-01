package repository

import (
	"math"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type ProductTypePercent struct {
	ProductType string  `json:"product_type"`
	Name        string  `json:"name"`
	Count       int     `json:"count"`
	Percent     float64 `json:"percent"`
}

type FacultyPercent struct {
	Faculty string  `json:"faculty"`
	Name    string  `json:"name"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

type YearAmount struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

type DashboardRepository struct {
	DB *gorm.DB
}

func (r *DashboardRepository) GetProductTypePercentPerStore() ([]ProductTypePercent, error) {
	var totalStore int64
	if err := r.DB.Model(&models.Booth{}).
		Where("store_id IS NOT NULL").
		Count(&totalStore).Error; err != nil {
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
		Joins("join booths on stores.id = booths.store_id").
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
			percent = math.Round(percent*100) / 100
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

func (r *DashboardRepository) GetFacultyPercent() ([]FacultyPercent, error) {
	var totalFaculty int64
	// นับจำนวนผู้ใช้ที่มี store_id != NULL
	if err := r.DB.Model(&models.User{}).
		Where("store_id IS NOT NULL").
		Count(&totalFaculty).Error; err != nil {
		return nil, err
	}

	var results []struct {
		Faculty string
		Name    string
		Count   int
	}

	err := r.DB.Table("users").
		Select("departments.faculties_id AS faculty, faculties.name, COUNT(*) as count").
		Joins("join departments on users.department_id = departments.id").
		Joins("join faculties on departments.faculties_id = faculties.id").
		Where("users.store_id IS NOT NULL").
		Group("departments.faculties_id, faculties.name").
		Order("count DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var percentResults []FacultyPercent
	for _, item := range results {
		percent := 0.0
		if totalFaculty > 0 {
			percent = (float64(item.Count) / float64(totalFaculty)) * 100
			percent = math.Round(percent*100) / 100
		}
		percentResults = append(percentResults, FacultyPercent{
			Faculty: item.Faculty,
			Name:    item.Name,
			Count:   item.Count,
			Percent: percent,
		})
	}
	return percentResults, nil
}

func (r *DashboardRepository) GetYearAmount() ([]YearAmount, error) {
	var results []YearAmount
	err := r.DB.Table("users").
		Select("users.year, COUNT(*) as count").
		Where("users.store_id IS NOT NULL").
		Group("users.year").
		Order("users.year ASC").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *DashboardRepository) GetTotalStores() (int, error) {
	var totalStores int64
	if err := r.DB.Model(&models.Store{}).Count(&totalStores).Error; err != nil {
		return 0, err
	}
	return int(totalStores), nil
}

func (r *DashboardRepository) GetTotalCancelled() (int, error) {
	var totalCancelled int64
	if err := r.DB.Table("notifications").Where("title = ?", "ปฏิเสธรับบูธ").Count(&totalCancelled).Error; err != nil {
		return 0, err
	}
	return int(totalCancelled), nil
}

func (r *DashboardRepository) GetTotalOutOfTime() (int, error) {
	var totalOutOfTime int64
	if err := r.DB.Table("notifications").Where("title = ?", "หมดเวลายืนยันรับบูธ").Count(&totalOutOfTime).Error; err != nil {
		return 0, err
	}
	return int(totalOutOfTime), nil
}
