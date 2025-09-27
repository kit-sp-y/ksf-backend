package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type DashboardService struct {
	Repo *repository.DashboardRepository
}

func NewDashboardService(repo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{Repo: repo}
}

func (s *DashboardService) GetProductTypePercentPerStore() ([]responses.ProductTypePercentResponse, error) {
	result, err := s.Repo.GetProductTypePercentPerStore()
	if err != nil {
		return nil, err
	}

	var resp []responses.ProductTypePercentResponse
	for _, r := range result {
		resp = append(resp, responses.ProductTypePercentResponse{
			ProductType: r.ProductType,
			Name:        r.Name,
			Count:       r.Count,
			Percent:     r.Percent,
		})
	}
	return resp, nil
}
