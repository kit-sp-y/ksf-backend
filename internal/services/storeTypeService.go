package services

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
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

func (s *StoreTypeService) DeleteStoreType(id string, reason string) error {
	return s.Repo.DeleteStoreType(id, reason)
}

func (s *StoreTypeService) UpdateStoreType(id string, name string) error {
	return s.Repo.UpdateStoreType(id, name)
}

func (s *StoreTypeService) CreateStoreType(name string) (*responses.StoreTypeResponse, error) {
	storeType := &models.StoreType{
		Id:   utils.GenerateUUID(),
		Name: name,
	}
	if err := s.Repo.CreateStoreType(storeType); err != nil {
		return nil, err
	}

	return &responses.StoreTypeResponse{
		Id:   storeType.Id,
		Name: storeType.Name,
	}, nil
}