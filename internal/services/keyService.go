package services

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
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

func (s *KeyService) CreateKeysAndReturn(amount int) ([]string, error) {
	var createdKeys []string
	var lastKey models.Key
	err := s.Repo.DB.
		Select("value").
		Order("value DESC").
		Where("value LIKE ?", "ksf-%").
		First(&lastKey).Error

	startMid := 0
	if err == nil {
		// ดึงเลขกลางจาก value เช่น "ksf-01-123456"
		re := regexp.MustCompile(`ksf-(\d{2})-\d{6}`)
		match := re.FindStringSubmatch(lastKey.Value)
		if len(match) == 2 {
			midInt, _ := strconv.Atoi(match[1])
			startMid = midInt
		}
	}

	for i := 1; i <= amount; i++ {
		mid := fmt.Sprintf("%02d", startMid+i)
		keyValue := utils.GenerateRandomKey(mid)
		key := &models.Key{
			Value:  keyValue,
			IsUsed: false,
		}
		if err := s.Repo.CreateKey(key); err != nil {
			return nil, err
		}
		createdKeys = append(createdKeys, keyValue)
	}
	return createdKeys, nil
}

func (s *KeyService) DeleteAllKeys() error {
	return s.Repo.DeleteAllKeys()
}

func (s *KeyService) DeleteKeyById(id string) error {
	return s.Repo.DeleteKeyById(id)
}
