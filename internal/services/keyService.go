package services

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type KeyService struct {
	Repo *repository.KeyRepository
}

func NewKeyService(repo *repository.KeyRepository) *KeyService {
	return &KeyService{
		Repo: repo,
	}
}

func (s *KeyService) GetKeys() ([]responses.KeyResponse, error) {
	keys, err := s.Repo.GetKeys()
	if err != nil {
		return nil, err
	}

	var response []responses.KeyResponse
	for _, key := range keys {
		var storeName *string

		if key.Store != nil {
			storeName = &key.Store.Name
		}

		response = append(response, responses.KeyResponse{
			Id:           key.Id,
			Value:        key.Value,
			IsUsed:       key.IsUsed,
			IsUseByStore: storeName,
		})
	}

	return response, nil
}

func (s *KeyService) GetKeysByStatus(isUsed bool) ([]responses.KeyResponse, error) {
	keys, err := s.Repo.GetKeysByStatus(isUsed)
	if err != nil {
		return nil, err
	}

	var response []responses.KeyResponse
	for _, key := range keys {
		var storeName *string
		if key.Store != nil {
			storeName = &key.Store.Name
		}
		response = append(response, responses.KeyResponse{
			Id:           key.Id,
			Value:        key.Value,
			IsUsed:       key.IsUsed,
			IsUseByStore: storeName,
		})
	}
	return response, nil
}
