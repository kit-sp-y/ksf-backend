package models

import (
    "time"

    "gorm.io/gorm"
)

type Product struct {
    Id          string         `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
    DeletedAt   gorm.DeletedAt `gorm:"index"`
    Name        string         `gorm:"uniqueIndex;not null"`
    Description string
    Price       float64        `gorm:"type:decimal(10,2);not null"`
    ImageURL    string

    StoreId *string
    Store   *Store  `gorm:"foreignKey:StoreId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}