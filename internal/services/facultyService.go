package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type FacultiesService struct {
	Repo *repository.FacultiesRepository
}

func (s *FacultiesService) GetFaculties() ([]responses.FacultiesResponse, error) {
	faculties, err := s.Repo.GetFaculties()
	if err != nil {
		return nil, err
	}
	var result []responses.FacultiesResponse
	for _, f := range faculties {
		result = append(result, responses.FacultiesResponse{
			Id:            f.Id,
			Name:          f.Name,
			FacultiesCode: f.FacultiesCode,
		})
	}
	return result, nil
}
