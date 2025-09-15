package models

import (
	"time"

	"gorm.io/gorm"
)

type Department struct {
	Id             string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
	Name           string         `gorm:"unique;not null"`
	DepartmentCode string         `gorm:"unique;not null"`

	FacultiesID *string
	Faculties   *Faculties `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
