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
func (s *KeyService) GetKeysUseAndNotUse() (used []responses.KeyResponse, notUsed []responses.KeyResponse, err error) {
	keysUsed, keysNotUsed, repoErr := s.Repo.GetKeysUseAndNotUse()
	if repoErr != nil {
		return nil, nil, repoErr
	}

	for _, key := range keysUsed {
		var storeName *string
		if key.Store != nil {
			storeName = &key.Store.Name
		}
		used = append(used, responses.KeyResponse{
			Id:           key.Id,
			Value:        key.Value,
			IsUsed:       key.IsUsed,
			IsUseByStore: storeName,
		})
	}

	for _, key := range keysNotUsed {
		var storeName *string
		if key.Store != nil {
			storeName = &key.Store.Name
		}
		notUsed = append(notUsed, responses.KeyResponse{
			Id:           key.Id,
			Value:        key.Value,
			IsUsed:       key.IsUsed,
			IsUseByStore: storeName,
		})
	}

	return used, notUsed, nil
}
