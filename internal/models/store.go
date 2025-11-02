package models

import (
	"time"

	"gorm.io/gorm"
)

type Store struct {
	Id          string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	Name        string         `gorm:"uniqueIndex;not null" json:"name"`
	Description string         `json:"description"`
	Location    string         `json:"location"`
	Image       string         `json:"image"`
	IsSuspended bool           `gorm:"default:false" json:"is_suspended"`
	IsRandomed  bool           `gorm:"default:false" json:"is_randomed"`

	ProductTypeId *string      `gorm:"not null"`
	ProductType   *ProductType `gorm:"foreignKey:ProductTypeId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"product_type"`

	StoreTypeId *string    `gorm:"not null"`
	StoreType   *StoreType `gorm:"foreignKey:StoreTypeId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"store_type"`
	Booth       *Booth     `gorm:"foreignKey:StoreId"`
	Users       []User     `gorm:"foreignKey:StoreId"`
}
