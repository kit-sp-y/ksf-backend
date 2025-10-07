package models

import (
	"time"

	"gorm.io/gorm"
)

type Notification struct {
	Id        string         `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Message   string         `gorm:"not null"`
	Title     string         `gorm:"not null"`
	Image     string         `json:"image,omitempty"`
	IsRead    bool           `gorm:"not null;default:false"`
	UserId    *string        `json:"userId,omitempty"`
	User      *User          `gorm:"foreignKey:UserId"`
}
