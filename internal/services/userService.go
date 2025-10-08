package services

import (
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type UserService struct {
	Repo                *repository.UserRepository
	NotificationService *NotificationService
	StoreService        *StoreService
}

func NewUserService(repo *repository.UserRepository, notificationService *NotificationService, storeService *StoreService) *UserService {
	return &UserService{Repo: repo, NotificationService: notificationService, StoreService: storeService}
}

func (s *UserService) ChangeProfile(id string, imageURL string) error {
	user, err := s.Repo.GetUserByID(id)
	if err != nil {
		return err
	}

	user.ProfileImageURL = imageURL
	err = s.Repo.UpdateUser(user)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) GetMemberFromStore(storeId string) (*responses.MemberResponse, error) {
	users, err := s.Repo.GetUsersByStoreID(storeId)
	if err != nil {
		return nil, err
	}
	var members []responses.ShowUserResponse
	for _, user := range users {
		members = append(members,
			responses.ShowUserResponse{
				Id:              user.Id,
				StudentID:       user.StudentID,
				Name:            user.Name,
				Department:      user.Department.Name,
				Faculty:         user.Department.Faculties.Name,
				Year:            user.Year,
				ProfileImageURL: user.ProfileImageURL,
				Role:            string(user.Role),
			},
		)
	}
	membersResponse := &responses.MemberResponse{
		Users: members,
	}

	return membersResponse, nil
}

func (s *UserService) AddUserToStore(storeID, email string) error {
	user, err := s.Repo.GetUserByEmail(email)

	if err != nil {
		return err
	}
	if user.StoreId != nil {
		return errors.New("user already in store")
	}
	store, err := s.StoreService.GetStoreById(storeID)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("store not found")
	}

	// สร้าง notification เพื่อขอให้ user กดยอมรับ
	if s.NotificationService != nil {
		userId := user.Id
		notiReq := requests.CreateNotificationRequest{
			Message: "มีคำเชิญให้คุณเข้าร่วมร้านค้า กรุณากดยอมรับเพื่อเข้าร่วม",
			Title:   "คำเชิญเข้าร่วมร้านค้า",
			UserId:  &userId,
			Image:   store.Image,
			StoreId: &storeID,
			Type:    "Action",
		}
		_, _ = s.NotificationService.CreateNotification(notiReq)
	}
	// ยังไม่เพิ่ม user เข้า store จนกว่าจะกดยอมรับ
	return nil
}

func (s *UserService) AcceptStoreInvite(userId, storeID string, notificationId string) error {
	user, err := s.Repo.GetUserByID(userId)
	if err != nil {
		return err
	}
	if user.StoreId != nil {
		return errors.New("user already in store")
	}
	user.StoreId = &storeID

	if err := s.Repo.UpdateUser(user); err != nil {
		return err
	}
	store, err := s.StoreService.GetStoreById(storeID)
	if err != nil || store == nil {
		return errors.New("store not found")
	}
	if s.NotificationService != nil && notificationId != "" {
		_ = s.NotificationService.ChangeTypeToRead(notificationId)
		notiReq := requests.CreateNotificationRequest{
			Message: "คุณได้เข้าร่วมร้านค้าเรียบร้อยแล้ว",
			Title:   "เข้าร่วมร้านค้าสำเร็จ",
			UserId:  &userId,
			Type:    "ReadOnly",
			StoreId: &storeID,
			Image:   store.Image,
		}
		_, _ = s.NotificationService.CreateNotification(notiReq)
	}
	return nil
}

func (s *UserService) RejectStoreInvite(notificationId string, storeID string, userId string) error {
	store, err := s.StoreService.GetStoreById(storeID)
	if err != nil || store == nil {
		return errors.New("store not found")
	}
	if s.NotificationService != nil {
		_ = s.NotificationService.ChangeTypeToRead(notificationId)
		notiReq := requests.CreateNotificationRequest{
			Message: "คุณได้ปฏิเสธคำเชิญเข้าร่วมร้านค้า",
			Title:   "ปฏิเสธคำเชิญในการเข้าร่วมร้านค้า",
			UserId:  &userId,
			Type:    "ReadOnly",
			StoreId: &storeID,
			Image:   store.Image,
		}
		_, _ = s.NotificationService.CreateNotification(notiReq)
	}
	return nil
}

func (s *UserService) RemoveUserFromStore(id string) error {
	user, err := s.Repo.GetUserByStudentID(id)
	if err != nil {
		return err
	}

	user.StoreId = nil
	err = s.Repo.UpdateUser(user)
	if err != nil {
		return err
	}
	return nil
}
