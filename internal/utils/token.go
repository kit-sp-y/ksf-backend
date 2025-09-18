package utils

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
)

var jwtKey = []byte("your_secret_key")

func GenerateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"id":   	user.Id,
		"role": 	user.Role,
		"exp":    	time.Now().Add(time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}