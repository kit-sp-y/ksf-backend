package services

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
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