package services

import (
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type FacultiesService struct {
	Repo *repository.FacultiesRepository
}

func NewFacultiesService(repo *repository.FacultiesRepository) *FacultiesService {
	return &FacultiesService{Repo: repo}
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

func (s *FacultiesService) CreateFaculties(req requests.CreateFacultiesRequest) (*responses.FacultiesResponse, error) {
	faculty := &models.Faculties{
		Name:          req.Name,
		FacultiesCode: req.FacultiesCode,
	}
	if err := s.Repo.CreateFaculties(faculty); err != nil {
		return nil, err
	}
	return &responses.FacultiesResponse{
		Id:            faculty.Id,
		Name:          faculty.Name,
		FacultiesCode: faculty.FacultiesCode,
	}, nil
}

func (s *FacultiesService) EditFaculties(id string, req requests.EditFacultiesRequest) (*responses.FacultiesResponse, error) {
	faculty, err := s.Repo.FindFacultiesByFacultiesCode(req.FacultiesCode)
	if err != nil {
		return nil, err
	}
	if faculty != nil && faculty.Id != id {
		return nil, errors.New("faculties_code already exists")
	}

	facultyByName, err := s.Repo.FindFacultiesByName(req.Name)
	if err != nil {
		return nil, err
	}
	if facultyByName != nil && facultyByName.Id != id {
		return nil, errors.New("faculties name already exists")
	}

	updateFaculty := &models.Faculties{
		Id:            id,
		Name:          req.Name,
		FacultiesCode: req.FacultiesCode,
	}
	if err := s.Repo.EditFaculties(updateFaculty); err != nil {
		return nil, err
	}
	return &responses.FacultiesResponse{
		Id:            updateFaculty.Id,
		Name:          updateFaculty.Name,
		FacultiesCode: updateFaculty.FacultiesCode,
	}, nil
}
