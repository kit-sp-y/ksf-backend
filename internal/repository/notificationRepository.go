package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type NotiRepository struct {
	db *gorm.DB
}

func NewNotiRepository(db *gorm.DB) *NotiRepository {
	return &NotiRepository{
		db: db,
	}
}

func (r *NotiRepository) CreateNotification(n *models.Notification) error {
	return r.db.Create(n).Error
}

func (r *NotiRepository) GetNotificationsByUserId(userId string) ([]models.Notification, error) {
	var notifications []models.Notification
	if err := r.db.
		Where("user_id = ?", userId).
		Find(&notifications).Error; err != nil {
		return nil, err
	}
	return notifications, nil
}
