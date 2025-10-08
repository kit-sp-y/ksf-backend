package models

import (
	"time"

	"gorm.io/gorm"
)

type TypeNoti string

const (
	ReadOnly TypeNoti = "ReadOnly"
	Action   TypeNoti = "Action"
)

type Notification struct {
	Id        string         `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Message   string         `gorm:"not null"`
	Title     string         `gorm:"not null"`
	Type      TypeNoti       `gorm:"not null;default:'ReadOnly'"`
	Image     string         `json:"image,omitempty"`
	IsRead    bool           `gorm:"not null;default:false"`
	StoreId   *string        `json:"storeId,omitempty"`
	Store     *Store         `gorm:"foreignKey:StoreId"`
	UserId    *string        `json:"userId,omitempty"`
	User      *User          `gorm:"foreignKey:UserId"`
}
