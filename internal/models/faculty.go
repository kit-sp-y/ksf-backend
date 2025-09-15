package models

import (
	"time"

	"gorm.io/gorm"
)

type Faculties struct {
	Id            string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
	FacultiesCode string         `gorm:"unique;not null"`
	Name          string         `gorm:"unique;not null"`
}
