package services

import (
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
	}
	if req.Image != nil {
		notification.Image = *req.Image
	}
	if req.UserId != nil {
		notification.UserId = req.UserId
	}
	if err := s.Repo.CreateNotification(notification); err != nil {
		return &responses.NotificationCreateResponse{Message: err.Error()}, err
	}
	return &responses.NotificationCreateResponse{Message: "สร้างการแจ้งเตือนสำเร็จ"}, nil
}
