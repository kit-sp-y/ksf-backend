package utils

import (
    "errors"
    "os"
    "strconv"
    "time"
    "github.com/golang-jwt/jwt/v5"
)

var (
    accessSecret  = []byte(os.Getenv("ACCESS_TOKEN_SECRET"))
    refreshSecret = []byte(os.Getenv("REFRESH_TOKEN_SECRET"))
    accessTTL     = time.Duration(getEnvInt("ACCESS_TOKEN_TTL_MIN", 15)) * time.Minute
    refreshTTL    = time.Duration(getEnvInt("REFRESH_TOKEN_TTL_DAY", 7)) * 24 * time.Hour
)

type AccessClaims struct {
    ID   string `json:"id"`
    Role string `json:"role"`
    jwt.RegisteredClaims
}

type RefreshClaims struct {
    ID string `json:"id"`
    jwt.RegisteredClaims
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
    claims := AccessClaims{
        ID:   userID,
        Role: role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTTL)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(accessSecret)
}

func GenerateRefreshToken(userID string) (string, error) {
    claims := RefreshClaims{
        ID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshTTL)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(refreshSecret)
}

func ParseAccess(tokenStr string) (*AccessClaims, error) {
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
    token, err := jwt.ParseWithClaims(tokenStr, &RefreshClaims{}, func(t *jwt.Token) (interface{}, error) {
        return refreshSecret, nil
    })
    if err != nil || !token.Valid {
        return nil, errors.New("invalid refresh token")
    }
    claims, _ := token.Claims.(*RefreshClaims)
    return claims, nil
}