package models

import (
	"time"

	"gorm.io/gorm"
)

type Status string

const (
	Free     Status = "free"
	Pending  Status = "pending"
	Approved Status = "approved"
)

type Booth struct {
	Id        string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Name      string         `json:"name"`
	Status    Status         `json:"status" gorm:"default:'free'"`
	StoreId   *string        `gorm:"column:store_id"`
	Store     *Store         `gorm:"foreignKey:StoreId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"store,omitempty"`
}
