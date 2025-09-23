package models

import (
	"time"
)

type TokenBlacklist struct {
	ID           string    `gorm:"primaryKey"`
	TokenID      string    `gorm:"uniqueIndex;not null"` // JWT ID สำหรับระบุ token เฉพาะ
	UserID       string    `gorm:"not null;index"`
	TokenType    string    `gorm:"not null"`       // "access" หรือ "refresh"
	RevokedAt    time.Time `gorm:"autoCreateTime"` // เวลาที่ token ถูก revoke
	TokenExpires time.Time `gorm:"not null;index"` // เวลาที่ token หมดอายุ (ใช้สำหรับ cleanup)
}

func (TokenBlacklist) TableName() string {
	return "revoked_tokens" 
}
