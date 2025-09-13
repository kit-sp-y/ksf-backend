package models

import (
	"time"

	"gorm.io/gorm"
)

type Key struct {
	Id             string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Value          string         `gorm:"uniqueIndex;not null"`
	IsUsed         bool           `gorm:"not null;default:false"`
	IsUseByStoreID *string
	Store          *Store `gorm:"foreignKey:IsUseByStoreID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
