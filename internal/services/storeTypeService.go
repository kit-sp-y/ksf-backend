package services

import (
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"gorm.io/gorm"
)

var ErrStoreTypeNotFound = errors.New("store type not found")

type StoreTypeService struct {
	Repo *repository.StoreTypeRepository
}

func NewStoreTypeService(repo *repository.StoreTypeRepository) *StoreTypeService {
	return &StoreTypeService{Repo: repo}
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

func (s *StoreTypeService) UpdateStoreType(id string, name string) error {
	_, err := s.Repo.GetStoreTypeByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrStoreTypeNotFound
		}
		return err
	}
	return s.Repo.UpdateStoreType(id, name)
}

func (s *StoreTypeService) CreateStoreType(name string) error {
	storeType := &models.StoreType{
		Id:   utils.GenerateUUID(),
		Name: name,
	}
	if err := s.Repo.CreateStoreType(storeType); err != nil {
		return err
	}
	return nil
}