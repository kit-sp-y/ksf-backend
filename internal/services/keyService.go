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

// KeyServiceInterface - Interface สำหรับ Service Layer
type KeyServiceInterface interface {
	GetKeys() ([]responses.KeyResponse, error)
	GetKeysUseAndNotUse() (used []responses.KeyResponse, notUsed []responses.KeyResponse, err error)
	CreateKeysAndReturn(amount int) ([]string, error)
	DeleteAllKeys() error
	DeleteKeyById(id string) error
}

type KeyService struct {
	Repo         repository.KeyRepositoryInterface
	KeyGenerator utils.KeyGenerator
}

// NewKeyService - Factory Method สำหรับสร้าง KeyService
// รับ Repository และ KeyGenerator เพื่อทำ Dependency Injection
func NewKeyService(repo repository.KeyRepositoryInterface) KeyServiceInterface {
	return &KeyService{
		Repo:         repo,
		KeyGenerator: utils.NewKSFKeyGenerator(), // ใช้ Factory Pattern สร้าง Generator
	}
}

// NewKeyServiceWithGenerator - Factory Method แบบกำหนด Generator เอง
// สำหรับกรณีที่ต้องการใช้ Generator แบบอื่น
func NewKeyServiceWithGenerator(repo repository.KeyRepositoryInterface, generator utils.KeyGenerator) KeyServiceInterface {
	return &KeyService{
		Repo:         repo,
		KeyGenerator: generator,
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

	// ใช้ Repository method แทนการเข้าถึง DB โดยตรง
	pattern := fmt.Sprintf("%s-%%", s.KeyGenerator.GetPrefix())
	lastKey, err := s.Repo.GetLastKey(pattern)

	startMid := 0
	if err == nil && lastKey != nil {
		// ดึงเลขกลางจาก value เช่น "ksf-01-123456"
		re := regexp.MustCompile(`\w+-(\d{2})-\d{6}`)
		match := re.FindStringSubmatch(lastKey.Value)
		if len(match) == 2 {
			midInt, _ := strconv.Atoi(match[1])
			startMid = midInt
		}
	}

	// ใช้ Strategy Pattern - KeyGenerator สำหรับสร้าง key
	for i := 1; i <= amount; i++ {
		mid := fmt.Sprintf("%02d", startMid+i)
		keyValue := s.KeyGenerator.Generate(mid)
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
