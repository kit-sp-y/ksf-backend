package models

import (
	"gorm.io/gorm"
	"time"
)

type Status string

const (
	Free     Status = "free"
	Pedding  Status = "pending"
	Approved Status = "approved"
)

type Booth struct {
	Id        string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Name      string         `json:"name"`
	Status    Status         `json:"status" gorm:"default:'free'"`
	StoreId   *string
	Store     *Store `gorm:"foreignKey:StoreId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
