package repository

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func (r *UserRepository) GetUsers() ([]models.User, error) {
	var users []models.User
	if err := r.DB.Select("Id", "StudentID", "Email", "Name", "Role", "ProfileImageURL", "PhoneNumber", "Year", "").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.DB.Select("Id", "StudentID", "Email", "Name", "PasswordHash", "Role", "ProfileImageURL", "PhoneNumber", "Year").
		Where("email = ?", email).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByID(id string) (*models.User, error) {
	var user models.User
	if err := r.DB.Select("Id", "StudentID", "Email", "Name", "Role", "ProfileImageURL", "PhoneNumber", "Year").
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}