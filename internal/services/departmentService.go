package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type DepartmentService struct {
	Repo *repository.DepartmentRepository
}

func (s *DepartmentService) GetAllDepartments() ([]responses.DepartmentResponse, error) {
	departments, err := s.Repo.GetAllDepartments()
	if err != nil {
		return nil, err
	}
	var result []responses.DepartmentResponse
	for _, d := range departments {
		result = append(result, responses.DepartmentResponse{
			Id:             d.Id,
			Name:           d.Name,
			DepartmentCode: d.DepartmentCode,
		})
	}
	return result, nil
}

func (s *DepartmentService) GetDepartmentsByFacultiesId(facultyId string) ([]responses.DepartmentResponse, error) {
	departments, err := s.Repo.GetDepartmentByFacultiesId(facultyId)
	if err != nil {
		return nil, err
	}
	var result []responses.DepartmentResponse
	for _, d := range departments {
		result = append(result, responses.DepartmentResponse{
			Id:             d.Id,
			Name:           d.Name,
			DepartmentCode: d.DepartmentCode,
		})
	}
	return result, nil
}
