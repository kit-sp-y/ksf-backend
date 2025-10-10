package services

import (
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
)

type NotificationService struct {
	Repo *repository.NotiRepository
}

func NewNotificationService(repo *repository.NotiRepository) *NotificationService {
	return &NotificationService{Repo: repo}
}

func (s *NotificationService) CreateNotification(req requests.CreateNotificationRequest) (*responses.NotificationCreateResponse, error) {
	notification := &models.Notification{
		Message: req.Message,
		Title:   req.Title,
		IsRead:  false,
		UserId:  req.UserId,
		Image:   req.Image,
		Type:    models.TypeNoti(req.Type),
		StoreId: req.StoreId,
	}
	if req.Image != "" {
		notification.Image = req.Image
	}
	if req.UserId != nil {
		notification.UserId = req.UserId
	}
	if err := s.Repo.CreateNotification(notification); err != nil {
		return &responses.NotificationCreateResponse{Message: err.Error()}, err
	}
	return &responses.NotificationCreateResponse{Message: "สร้างการแจ้งเตือนสำเร็จ"}, nil
}

func (s *NotificationService) GetNotificationsByUserId(userId string) ([]responses.NotificationResponse, error) {
	notifications, err := s.Repo.GetNotificationsByUserId(userId)
	if err != nil {
		return nil, err
	}
	var resp []responses.NotificationResponse
	for _, n := range notifications {
		resp = append(resp, responses.NotificationResponse{
			Id:        n.Id,
			CreatedAt: n.CreatedAt.Format(time.RFC3339), // แปลงเป็น string
			Message:   n.Message,
			Title:     n.Title,
			Image:     n.Image,
			UserId:    n.UserId,
			IsRead:    n.IsRead,
			Type:      string(n.Type),
			StoreId:   n.StoreId,
		})
	}
	return resp, nil
}

func (s *NotificationService) MarkAsRead(notificationId string) error {
	return s.Repo.UpdateIsRead(notificationId, true)
}

func (s *NotificationService) ChangeTypeToRead(notificationId string) error {
	return s.Repo.ChangeTypeToRead(notificationId)
}
