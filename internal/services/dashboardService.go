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

func (s *DashboardService) GetFacultyPercent() ([]responses.FacultyPercentResponse, error) {
	result, err := s.Repo.GetFacultyPercent()
	if err != nil {
		return nil, err
	}

	var resp []responses.FacultyPercentResponse
	for _, r := range result {
		resp = append(resp, responses.FacultyPercentResponse{
			Faculty: r.Faculty,
			Name:    r.Name,
			Count:   r.Count,
			Percent: r.Percent,
		})
	}
	return resp, nil
}

func (s *DashboardService) GetYearAmount() ([]responses.YearAmountResponse, error) {
	result, err := s.Repo.GetYearAmount()
	if err != nil {
		return nil, err
	}

	var resp []responses.YearAmountResponse
	for _, r := range result {
		resp = append(resp, responses.YearAmountResponse{
			Year:  r.Year,
			Count: r.Count,
		})
	}
	return resp, nil
}

func (s *DashboardService) GetDashboardData() (responses.DashboardDataResponse, error) {
	// เรียก repository methods แยกกัน 3 อัน
	totalStores, err := s.Repo.GetTotalStores()
	if err != nil {
		return responses.DashboardDataResponse{}, err
	}

	totalCancelled, err := s.Repo.GetTotalCancelled()
	if err != nil {
		return responses.DashboardDataResponse{}, err
	}

	totalOutOfTime, err := s.Repo.GetTotalOutOfTime()
	if err != nil {
		return responses.DashboardDataResponse{}, err
	}

	// รวมผลลัพธ์เป็น response เดียว
	resp := responses.DashboardDataResponse{
		TotalStores:    totalStores,
		TotalCancelled: totalCancelled,
		TotalOutOfTime: totalOutOfTime,
	}
	return resp, nil
}
