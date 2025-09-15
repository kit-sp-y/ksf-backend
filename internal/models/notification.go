package models

import (
	"time"

	"gorm.io/gorm"
)

type Notification struct {
	Id        string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Message   string         `gorm:"not null"`
	Title     string         `gorm:"not null"`
	IsRead    bool           `gorm:"not null;default:false"`
	UserId    *string        
	User      *User          `gorm:"foreignKey:UserId"`
}
