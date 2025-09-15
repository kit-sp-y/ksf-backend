package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	Admin         UserRole = "admin"
	Member        UserRole = "member"
	Store_Manager UserRole = "manager"
)

type User struct {
	Id              string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	StudentID       string         `gorm:"uniqueIndex"`
	Email           string         `gorm:"uniqueIndex;not null"`
	Name            string         `gorm:"not null"`
	PasswordHash    string         `gorm:"not null"`
	Role            UserRole       `gorm:"not null;default:'member'"`
	ProfileImageURL string
	PhoneNumber     string
	Year            int

	DepartmentID *string    
	Department   *Department `gorm:"foreignKey:DepartmentID"`

	StoreId *string 
	Store   *Store  `gorm:"foreignKey:StoreId"`
}
