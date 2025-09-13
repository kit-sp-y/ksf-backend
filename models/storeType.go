package models

import (
	"time"

	"gorm.io/gorm"
)

type StoreType struct {
	Id        string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Name      string         `gorm:"uniqueIndex;not null"`
	TypeName  string         `gorm:"not null"`
}
