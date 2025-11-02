package services

import (
	"errors"
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/builders"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type StoreService struct {
	Repo                *repository.StoreRepository
	NotificationService *NotificationService
	UserService         *UserService
}

func NewStoreService(repo *repository.StoreRepository, notificationService *NotificationService, userService *UserService) *StoreService {
	return &StoreService{
		Repo:                repo,
		NotificationService: notificationService,
		UserService:         userService,
	}
}

func (s *StoreService) GetStoresHaveBooth(storeTypes []string, productTypes []string) ([]responses.StoreHaveBoothResponse, error) {
	modelStores, err := s.Repo.GetStoresHaveBooth(storeTypes, productTypes)
	if err != nil {
		return nil, err
	}
	var stores []responses.StoreHaveBoothResponse
	for _, store := range modelStores {
		var boothResp *responses.BoothResponse
		if store.Booth != nil {
			boothResp = &responses.BoothResponse{
				Id:     store.Booth.Id,
				Name:   store.Booth.Name,
				Status: store.Booth.Status,
			}
		}
		var productTypeName, storeTypeName string
		if store.ProductType != nil {
			productTypeName = store.ProductType.Name
		}
		if store.StoreType != nil {
			storeTypeName = store.StoreType.Name
		}
		stores = append(stores, responses.StoreHaveBoothResponse{
			Id:          store.Id,
			Name:        store.Name,
			IsSuspended: store.IsSuspended,
			IsRandomed:  store.IsRandomed,
			ProductType: productTypeName,
			StoreType:   storeTypeName,
			Image:       &store.Image,
			Booth:       boothResp,
		})
	}
	return stores, nil
}

func (s *StoreService) GetStoresNoBooth(storeTypes []string, productTypes []string) ([]responses.StoreNoBoothResponse, error) {
	modelStores, err := s.Repo.GetStoresNoBooth(storeTypes, productTypes)
	if err != nil {
		return nil, err
	}
	var stores []responses.StoreNoBoothResponse
	for _, store := range modelStores {
		var productTypeName, storeTypeName string
		if store.ProductType != nil {
			productTypeName = store.ProductType.Name
		}
		if store.StoreType != nil {
			storeTypeName = store.StoreType.Name
		}
		stores = append(stores, responses.StoreNoBoothResponse{
			Id:          store.Id,
			Name:        store.Name,
			IsSuspended: store.IsSuspended,
			IsRandomed:  store.IsRandomed,
			ProductType: productTypeName,
			StoreType:   storeTypeName,
			Image:       &store.Image,
			Booth:       nil,
		})
	}
	return stores, nil
}

func (s *StoreService) GetStoreById(id string) (*responses.StoreResponse, error) {
	store, err := s.Repo.GetStoreById(id)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, nil
	}

	var boothResp *responses.BoothResponse
	if store.Booth != nil {
		boothResp = &responses.BoothResponse{
			Id:     store.Booth.Id,
			Name:   store.Booth.Name,
			Status: store.Booth.Status,
		}
	}

	var productTypeName, storeTypeName *string
	if store.ProductType != nil {
		productTypeName = &store.ProductType.Name
	}
	if store.StoreType != nil {
		storeTypeName = &store.StoreType.Name
	}

	var deletedAt *string
	if store.DeletedAt.Valid {
		str := store.DeletedAt.Time.Format("2006-01-02T15:04:05Z07:00")
		deletedAt = &str
	}

	storeResponse := &responses.StoreResponse{
		Id:            store.Id,
		CreatedAt:     store.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     store.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		DeletedAt:     deletedAt,
		Name:          store.Name,
		Description:   store.Description,
		Location:      store.Location,
		Image:         store.Image,
		IsSuspended:   store.IsSuspended,
		IsRandomed:    store.IsRandomed,
		ProductTypeId: store.ProductTypeId,
		ProductType:   productTypeName,
		StoreTypeId:   store.StoreTypeId,
		StoreType:     storeTypeName,
		Booth:         boothResp,
		// Users:      // ใส่ถ้ามีข้อมูล users
	}

	return storeResponse, nil
}

func (s *StoreService) CreateStore(store *requests.CreateStoreRequest) error {
	existingStore, err := s.Repo.FindStoreByName(store.Name)
	if err != nil {
		return err
	}
	if existingStore != nil {
		return errors.New("ชื่อนี้ถูกใช้ไปแล้ว")
	}

	// ใช้ Builder Pattern สร้าง Store
	newStore := builders.NewStoreBuilder().
		WithName(store.Name).
		WithStoreTypeId(store.StoreTypeId).
		WithProductTypeId(store.ProductTypeId).
		WithIsSuspended(false).
		Build()

	err = s.Repo.CreateStore(newStore)
	if err != nil {
		return err
	}

	if s.NotificationService != nil && store.UserId != "" {
		userId := store.UserId
		notiReq := requests.CreateNotificationRequest{
			Message: "ร้านค้าของคุณลงทะเบียนเรียบร้อยแล้ว ท่านสามารถเพิ่มข้อมูลร้านค้า เพิ่มสมาชิกและรอสิทธิ์ในการสุ่มบูธได้เลย",
			Title:   "ลงทะเบียนร้านค้าสำเร็จ",
			UserId:  &userId,
			Type:    "Info",
		}
		_, _ = s.NotificationService.CreateNotification(notiReq)
	}

	return nil
}

func (s *StoreService) GetAllStores(req *requests.GetAllStoresRequest) ([]responses.StoreResponse, error) {
	modelStores, err := s.Repo.GetAllStores(req.StoreTypes, req.ProductTypes, req.IsSuspended)
	if err != nil {
		return nil, err
	}

	var stores []responses.StoreResponse
	for _, store := range modelStores {
		var boothResp *responses.BoothResponse
		if store.Booth != nil {
			boothResp = &responses.BoothResponse{
				Id:     store.Booth.Id,
				Name:   store.Booth.Name,
				Status: store.Booth.Status,
			}
		}

		var productTypeName, storeTypeName *string
		if store.ProductType != nil {
			productTypeName = &store.ProductType.Name
		}
		if store.StoreType != nil {
			storeTypeName = &store.StoreType.Name
		}

		var deletedAt *string
		if store.DeletedAt.Valid {
			str := store.DeletedAt.Time.Format("2006-01-02T15:04:05Z07:00")
			deletedAt = &str
		}

		storeResp := responses.StoreResponse{
			Id:            store.Id,
			CreatedAt:     store.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:     store.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
			DeletedAt:     deletedAt,
			Name:          store.Name,
			Description:   store.Description,
			Location:      store.Location,
			Image:         store.Image,
			IsSuspended:   store.IsSuspended,
			IsRandomed:    store.IsRandomed,
			ProductTypeId: store.ProductTypeId,
			ProductType:   productTypeName,
			StoreTypeId:   store.StoreTypeId,
			StoreType:     storeTypeName,
			Booth:         boothResp,
			// Users:      // ใส่ถ้ามีข้อมูล users
		}
		stores = append(stores, storeResp)
	}
	return stores, nil
}

func (s *StoreService) UpdateStoreSuspension(id string, isSuspended bool, reason string) error {

	err := s.Repo.UpdateStoreSuspension(id, isSuspended)
	if err != nil {
		return err
	}
	membersResp, err := s.UserService.GetMemberFromStore(id)
	if err != nil || membersResp == nil {
		return nil
	}
	var msg, title string
	if isSuspended {
		title = "ร้านค้าถูกระงับการใช้งาน"
		msg = "ร้านค้าของคุณถูกระงับ: " + reason
	} else {
		title = "ร้านค้ากลับมาเปิดใช้งาน"
		msg = "ร้านค้าของคุณกลับมาเปิดใช้งานแล้ว : " + reason
	}

	for _, user := range membersResp.Users {
		if user.Id != "" {
			notiReq := requests.CreateNotificationRequest{
				Message: msg,
				Title:   title,
				UserId:  &user.Id,
				Type:    "ReadOnly",
			}
			if s.NotificationService != nil {
				_, _ = s.NotificationService.CreateNotification(notiReq)
			}
		}
	}
	return nil
}

func (s *StoreService) ChangeStoreProfile(storeId string, imageURL string) error {
	store, err := s.Repo.GetStoreById(storeId)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("store not found")
	}

	// ใช้ Builder Pattern สำหรับการอัพเดทร้านค้า
	updatedStore := builders.NewStoreBuilder().
		WithId(store.Id).
		WithName(store.Name).
		WithDescription(store.Description).
		WithLocation(store.Location).
		WithImage(imageURL).
		WithIsSuspended(store.IsSuspended).
		WithIsRandomed(store.IsRandomed).
		WithProductTypeId(store.ProductTypeId).
		WithStoreTypeId(store.StoreTypeId).
		WithCreatedAt(store.CreatedAt).
		WithUpdatedAt(time.Now()).
		Build()

	err = s.Repo.UpdateStore(updatedStore)
	if err != nil {
		return err
	}
	return nil
}
func (s *StoreService) UpdateStore(id string, req *requests.UpdateStoreRequest) error {
	store, err := s.Repo.GetStoreById(id)
	if err != nil {
		return err
	}

	// เริ่มต้น Builder จาก Store เดิม
	builder := builders.NewStoreBuilder().
		WithId(store.Id).
		WithName(store.Name).
		WithDescription(store.Description).
		WithLocation(store.Location).
		WithImage(store.Image).
		WithIsSuspended(store.IsSuspended).
		WithIsRandomed(store.IsRandomed).
		WithProductTypeId(store.ProductTypeId).
		WithStoreTypeId(store.StoreTypeId).
		WithCreatedAt(store.CreatedAt)

	// อัพเดทเฉพาะฟิลด์ที่มีการเปลี่ยนแปลง
	if req.Name != nil && *req.Name != store.Name {
		existingStore, err := s.Repo.FindStoreByName(*req.Name)
		if err != nil {
			return err
		}
		if existingStore != nil {
			return errors.New("ชื่อนี้ถูกใช้ไปแล้ว")
		}
		builder = builder.WithName(*req.Name)
	}

	if req.Description != nil {
		builder = builder.WithDescription(*req.Description)
	}

	if req.ImageURL != nil {
		builder = builder.WithImage(*req.ImageURL)
	}

	if req.ProductTypeId != nil {
		builder = builder.WithProductTypeId(req.ProductTypeId)
	}

	if req.StoreTypeId != nil {
		builder = builder.WithStoreTypeId(req.StoreTypeId)
	}

	// สร้าง Store ที่อัพเดทแล้วพร้อมเวลาที่แก้ไข
	updatedStore := builder.WithUpdatedAt(time.Now()).Build()

	return s.Repo.UpdateStore(updatedStore)
}

func (s *StoreService) UpdateStoreRandomed(id string, isRandomed bool) error {
	store, err := s.Repo.GetStoreById(id)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("record not found")
	}
	// ถ้าเคย random แล้ว ห้าม random ซ้ำ
	if store.IsRandomed && isRandomed {
		return errors.New("store has already been randomized")
	}
	return s.Repo.UpdateStoreRandomed(id, isRandomed)
}
