// internal/services/boothService.go
package services

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
)

type BoothService struct {
	Repo                *repository.BoothRepository
	StoreRepo           *repository.StoreRepository
	NotificationService *NotificationService
	UserService         *UserService
}

func NewBoothService(repo *repository.BoothRepository, storeRepo *repository.StoreRepository, notificationService *NotificationService, userService *UserService) *BoothService {
	return &BoothService{
		Repo:                repo,
		StoreRepo:           storeRepo,
		NotificationService: notificationService,
		UserService:         userService,
	}
}

func normalizeBoothName(in string) string {
	s := strings.TrimSpace(in)
	s = strings.TrimPrefix(s, "M-")
	s = strings.TrimPrefix(s, "M")

	if n, err := strconv.Atoi(s); err == nil {
		return fmt.Sprintf("M%02d", n)
	}

	return "M" + s
}

func (s *BoothService) CreateBooth(req requests.CreateBoothRequest) (*models.Booth, error) {
	name := normalizeBoothName(req.Name)

	newBooth := &models.Booth{
		Name: name,
	}

	if err := s.Repo.CreateBooth(newBooth); err != nil {
		return nil, err
	}
	return newBooth, nil
}

func (s *BoothService) CreateBooths(req requests.CreateBoothsRequest) ([]*models.Booth, error) {
	maxNum, err := s.Repo.GetMaxBoothNumber()
	if err != nil {
		return nil, err
	}

	created := make([]*models.Booth, 0, req.Amount)

	for i := 1; i <= req.Amount; i++ {
		boothName := fmt.Sprintf("M%02d", maxNum+i)
		boothName = normalizeBoothName(boothName)

		newBooth := &models.Booth{
			Name: boothName,
		}
		if err := s.Repo.CreateBooth(newBooth); err != nil {
			return nil, err
		}
		created = append(created, newBooth)
	}

	return created, nil
}

func (s *BoothService) GetAllBooths() ([]models.Booth, error) {
	return s.Repo.GetAllBooths()
}

func (s *BoothService) DeleteAllBooths() error {
	return s.Repo.DeleteAllBooths()
}

// 8. กดยืนยัน - Assign booth to store (pending status)
func (s *BoothService) AssignBoothToStore(boothId, storeId string) error {
	booth, err := s.Repo.GetBoothById(boothId)
	if err != nil {
		return err
	}
	if booth.Status != models.Free {
		return errors.New("booth is not available")
	}

	store, err := s.StoreRepo.GetStoreById(storeId)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("store not found")
	}

	// 8.1 Update booth to pending
	booth.Status = models.Pending
	booth.StoreId = &storeId
	booth.UpdatedAt = time.Now()

	if err := s.Repo.UpdateBooth(booth); err != nil {
		return err
	}

	// 8.2 Create notification for all members
	membersResp, err := s.UserService.GetMemberFromStore(storeId)
	if err != nil || membersResp == nil {
		return err
	}

	title := "ยืนยันสิทธิ์ในการรับบูธ"
	message := fmt.Sprintf("ร้านของคุณได้รับบูธ %s กรุณายืนยันภายในระยะเวลา 10 นาที(dev) หากไม่ยืนยันจะถูกตัดสิทธิ์ในการรับบูธ", booth.Name)

	for _, user := range membersResp.Users {
		_, err := s.NotificationService.CreateNotification(requests.CreateNotificationRequest{
			Title:   title,
			Message: message,
			UserId:  &user.Id,
			Type:    "Action",
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// 9.1 Auto-cancel expired pending booths (cron job)
func (s *BoothService) CancelExpiredPendingBooths() error {
	booths, err := s.Repo.GetPendingBoothsOlderThanMinutes(10) // 10 minutes for testing
	if err != nil {
		return err
	}

	for _, booth := range booths {
		if booth.StoreId == nil {
			continue
		}

		// 9.1.1 Update booth to free
		booth.Status = models.Free
		originalStoreId := *booth.StoreId
		booth.StoreId = nil
		booth.UpdatedAt = time.Now()

		if err := s.Repo.UpdateBooth(&booth); err != nil {
			return err
		}

		// 9.1.2 Create notification
		membersResp, err := s.UserService.GetMemberFromStore(originalStoreId)
		if err != nil || membersResp == nil {
			continue
		}

		title := "หมดเวลายืนยันรับบูธ"
		message := "ท่านไม่ได้รับบูธภายในระยะเวลาที่กำหนด"

		for _, user := range membersResp.Users {
			_, err := s.NotificationService.CreateNotification(requests.CreateNotificationRequest{
				Title:   title,
				Message: message,
				UserId:  &user.Id,
				Type:    "ReadOnly",
			})
			if err != nil {
				continue
			}
		}
	}

	return nil
}

// 9.2 Accept booth before deadline
func (s *BoothService) AcceptBooth(boothId, storeId string) error {
	booth, err := s.Repo.GetBoothById(boothId)
	if err != nil {
		return err
	}

	if booth.Status != models.Pending {
		return errors.New("booth is not in pending status")
	}

	if booth.StoreId == nil || *booth.StoreId != storeId {
		return errors.New("booth is not assigned to this store")
	}

	// --- เพิ่ม timestamp-based check ป้องกัน race condition ---
	if time.Since(booth.UpdatedAt).Hours() > 72 {
		return errors.New("booth pending expired")
	}

	store, err := s.StoreRepo.GetStoreById(storeId)
	if err != nil {
		return err
	}
	if store == nil {
		return errors.New("store not found")
	}

	// 9.2.1 Update booth to approved
	booth.Status = models.Approved
	booth.UpdatedAt = time.Now()

	if err := s.Repo.UpdateBooth(booth); err != nil {
		return err
	}

	// 9.2.2 Update store booth relation (already linked via StoreId)
	// No additional action needed since Store.Booth is accessed via foreign key

	// 9.2.3 Create notification
	membersResp, err := s.UserService.GetMemberFromStore(storeId)
	if err != nil || membersResp == nil {
		return err
	}

	title := "ยืนยันสิทธิ์รับบูธสำเร็จ"
	message := fmt.Sprintf("บูธ %s ถูกรับโดยร้าน %s เรียบร้อย", booth.Name, store.Name)

	for _, user := range membersResp.Users {
		_, err := s.NotificationService.CreateNotification(requests.CreateNotificationRequest{
			Title:   title,
			Message: message,
			UserId:  &user.Id,
		})
		if err != nil {
			continue
		}
	}

	return nil
}

func (s *BoothService) GetBoothsByStoreId(storeId string) ([]models.Booth, error) {
	return s.Repo.GetBoothsByStoreId(storeId)
}

// Reject booth by boothId (manual reject)
func (s *BoothService) RejectBooth(boothId string) error {
	booth, err := s.Repo.GetBoothById(boothId)
	if err != nil {
		return err
	}
	if booth.StoreId == nil {
		return errors.New("booth is not assigned to any store")
	}

	// Update booth to free
	booth.Status = models.Free
	originalStoreId := *booth.StoreId
	booth.StoreId = nil
	booth.UpdatedAt = time.Now()

	if err := s.Repo.UpdateBooth(booth); err != nil {
		return err
	}

	// Create notification for all members in the store
	membersResp, err := s.UserService.GetMemberFromStore(originalStoreId)
	if err != nil || membersResp == nil {
		return nil // ไม่ต้อง return error เพื่อให้ reject สำเร็จแม้แจ้งเตือนล้มเหลว
	}

	title := "ปฏิเสธรับบูธ"
	message := "ร้านของคุณได้ปฏิเสธการรับบูธนี้"

	for _, user := range membersResp.Users {
		_, _ = s.NotificationService.CreateNotification(requests.CreateNotificationRequest{
			Title:   title,
			Message: message,
			UserId:  &user.Id,
			Type:    "ReadOnly",
		})
	}

	return nil
}
