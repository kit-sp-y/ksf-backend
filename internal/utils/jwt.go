package utils

import (
	"errors"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
)

type AccessClaims struct {
	ID      string `json:"id"`
	Role    string `json:"role"`
	TokenID string `json:"token_id"` // Token ID for blacklisting
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	ID      string `json:"id"`
	TokenID string `json:"token_id"` // Token ID for blacklisting
	jwt.RegisteredClaims
}

func init() {
	// Validate and set access token secret
	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")
	if accessTokenSecret == "" {
		log.Fatal("ACCESS_TOKEN_SECRET environment variable is required")
	}
	accessSecret = []byte(accessTokenSecret)
	// Validate and set refresh token secret
	refreshTokenSecret := os.Getenv("REFRESH_TOKEN_SECRET")
	if refreshTokenSecret == "" {
		log.Fatal("REFRESH_TOKEN_SECRET environment variable is required")
	}
	refreshSecret = []byte(refreshTokenSecret)
	accessTTL = time.Duration(getEnvInt("ACCESS_TOKEN_TTL_MIN", 15)) * time.Minute
	refreshTTL = time.Duration(getEnvInt("REFRESH_TOKEN_TTL_DAY", 7)) * 24 * time.Hour
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func GenerateAccessToken(userID, role string) (string, error) {
	if len(accessSecret) == 0 {
		return "", errors.New("access token secret not configured")
	}

	tokenID := uuid.New().String()
	claims := AccessClaims{
		ID:      userID,
		Role:    role,
		TokenID: tokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        tokenID, // Set JTI claim as well
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(accessSecret)
}

func GenerateRefreshToken(userID string) (string, error) {
	if len(refreshSecret) == 0 {
		return "", errors.New("refresh token secret not configured")
	}

	tokenID := uuid.New().String()
	claims := RefreshClaims{
		ID:      userID,
		TokenID: tokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        tokenID, 
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(refreshSecret)
}

func ParseAccess(tokenStr string) (*AccessClaims, error) {
	if len(accessSecret) == 0 {
		return nil, errors.New("access token secret not configured")
	}

	token, err := jwt.ParseWithClaims(tokenStr, &AccessClaims{}, func(t *jwt.Token) (interface{}, error) {
		return accessSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid access token")
	}
	claims, _ := token.Claims.(*AccessClaims)
	return claims, nil
}

func ParseRefresh(tokenStr string) (*RefreshClaims, error) {
	if len(refreshSecret) == 0 {
		return nil, errors.New("refresh token secret not configured")
	}

	token, err := jwt.ParseWithClaims(tokenStr, &RefreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		return refreshSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}
	claims, _ := token.Claims.(*RefreshClaims)
	return claims, nil
}
