package repository

import (
	"context"
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"gorm.io/gorm"
)

type TokenBlacklistRepository struct {
	DB *gorm.DB
}

func NewTokenBlacklistRepository(db *gorm.DB) *TokenBlacklistRepository {
	return &TokenBlacklistRepository{DB: db}
}

// BlacklistToken adds a token to the blacklist
func (r *TokenBlacklistRepository) BlacklistToken(ctx context.Context, tokenID, userID, tokenType string, tokenExpires time.Time) error {
	blacklistedToken := &models.TokenBlacklist{
		ID:           utils.GenerateUUID(),
		TokenID:      tokenID,
		UserID:       userID,
		TokenType:    tokenType,
		TokenExpires: tokenExpires,
		RevokedAt:    time.Now(),
	}

	return r.DB.WithContext(ctx).Create(blacklistedToken).Error
}

// IsTokenBlacklisted checks if a token is blacklisted
func (r *TokenBlacklistRepository) IsTokenBlacklisted(ctx context.Context, tokenID string) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).
		Model(&models.TokenBlacklist{}).
		Where("token_id = ? AND token_expires > ?", tokenID, time.Now()).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// CleanupExpiredTokens removes expired tokens from blacklist
func (r *TokenBlacklistRepository) CleanupExpiredTokens(ctx context.Context) error {
	return r.DB.WithContext(ctx).
		Where("token_expires <= ?", time.Now()).
		Delete(&models.TokenBlacklist{}).Error
}

// BlacklistAllUserTokens blacklists all refresh tokens for a user
func (r *TokenBlacklistRepository) BlacklistAllUserTokens(ctx context.Context, userID string) error {
	return r.DB.WithContext(ctx).
		Model(&models.TokenBlacklist{}).
		Where("user_id = ? AND token_type = 'refresh' AND token_expires > ?", userID, time.Now()).
		Update("token_expires", time.Now()).Error
}
