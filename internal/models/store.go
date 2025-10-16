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
	Name        string         `gorm:"uniqueIndex;not null"`
	Description string
	Location    string
	Image       string
	IsSuspended bool `gorm:"default:false"`
	IsRandomed  bool `gorm:"default:false" json:"is_randomed"`

	ProductTypeId *string      `gorm:"not null"`
	ProductType   *ProductType `gorm:"foreignKey:ProductTypeId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	StoreTypeId *string    `gorm:"not null"`
	StoreType   *StoreType `gorm:"foreignKey:StoreTypeId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Booth       *Booth     `gorm:"foreignKey:StoreId"`
	Users       []User     `gorm:"foreignKey:StoreId"`
}
