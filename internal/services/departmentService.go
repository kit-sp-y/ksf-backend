package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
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
	return mappers.MapDepartmentsToResponse(departments), nil
}

func (s *DepartmentService) GetDepartmentsByFacultiesId(facultyId string) ([]responses.DepartmentResponse, error) {
	departments, err := s.Repo.GetDepartmentsByFacultiesId(facultyId)
	if err != nil {
		return nil, err
	}
	return mappers.MapDepartmentsToResponse(departments), nil
}
