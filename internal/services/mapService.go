package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type MapService struct {
	Repo *repository.MapRepository
}

func NewMapService(repo *repository.MapRepository) *MapService {
	return &MapService{Repo: repo}
}

func (s *MapService) GetMaps() ([]responses.MapResponse, error) {
	maps, err := s.Repo.GetMaps()
	if err != nil {
		return nil, err
	}
	var resp []responses.MapResponse
	for _, m := range maps {
		resp = append(resp, responses.MapResponse{
			Id:    m.Id,
			Title: m.Title,
			Image: m.Image,
		})
	}
	return resp, nil
}

func (s *MapService) CreateMap(req requests.CreateMapRequest) (*responses.MapResponse, error) {
	mapModel := &models.Map{
		Title: req.Title,
		Image: req.Image,
	}
	if err := s.Repo.CreateMap(mapModel); err != nil {
		return nil, err
	}
	return &responses.MapResponse{
		Id:    mapModel.Id,
		Title: mapModel.Title,
		Image: mapModel.Image,
	}, nil
}

func (s *MapService) UpdateMap(id string, req requests.UpdateMapRequest) (*responses.MapResponse, error) {
	mapModel, err := s.Repo.FindMapById(id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		mapModel.Title = *req.Title
	}
	if req.Image != nil {
		mapModel.Image = *req.Image
	}
	if err := s.Repo.UpdateMap(mapModel); err != nil {
		return nil, err
	}
	return &responses.MapResponse{
		Id:    mapModel.Id,
		Title: mapModel.Title,
		Image: mapModel.Image,
	}, nil
}

func (s *MapService) DeleteAllMaps() error {
	return s.Repo.DeleteAllMaps()
}

func (s *MapService) DeleteMapById(id string) error {
	return s.Repo.DeleteMapById(id)
}
