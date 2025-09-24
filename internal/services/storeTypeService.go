package services

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type StoreTypeService struct {
    Repo *repository.StoreTypeRepository
}

func NewStoreTypeService(repo *repository.StoreTypeRepository) *StoreTypeService {
    return &StoreTypeService{
        Repo: repo,
    }
}

func (s *StoreTypeService) GetStoreTypes() ([]responses.StoreTypeResponse, error) {
    storeTypes, err := s.Repo.GetStoreTypes()
    if err != nil {
        return nil, err
    }

    var response []responses.StoreTypeResponse
    for _, st := range storeTypes {
        response = append(response, responses.StoreTypeResponse{
            Id:   st.Id,
            Name: st.Name,
        })
    }

    return response, nil
}