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

