package repository

import (
	"context"
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

type UserRepositoryInterface interface {
	Create(ctx context.Context, userRegister *models.User) error
	FindByEmail(ctx context.Context, email string) (*responses.UserResponse, error)
	FindByStudentID(ctx context.Context, studentID string) (*responses.UserResponse, error)
	FindByPhoneNumber(ctx context.Context, phoneNumber string) (*responses.UserResponse, error)
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) Create(ctx context.Context, userRegister *models.User) error {
	model, err := mappers.FromUserToModel(userRegister)
	if model == nil {
		return err
	}

	result := r.DB.WithContext(ctx).Create(model)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*responses.UserResponse, error) {
	var user models.User
	result := r.DB.WithContext(ctx).Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func (r *UserRepository) FindByStudentID(ctx context.Context, studentID string) (*responses.UserResponse, error) {
	var user models.User
	result := r.DB.WithContext(ctx).Where("student_id = ?", studentID).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func (r *UserRepository) FindByPhoneNumber(ctx context.Context, phoneNumber string) (*responses.UserResponse, error) {
	var user models.User
	result := r.DB.WithContext(ctx).Where("phone_number = ?", phoneNumber).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB.
		Preload("Department").
		Preload("Department.Faculties").
		Where("email = ?", email).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := r.DB.
		Preload("Department").
		Preload("Department.Faculties").
		Where("id = ?", id).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateUser(user *models.User) error {
    result := r.DB.Save(user)
    return result.Error
}

func (r *UserRepository) GetUsersByStoreID(storeID string) ([]models.User, error) {
    var users []models.User
    err := r.DB.
        Preload("Department").
        Preload("Department.Faculties").
        Where("store_id = ?", storeID).
        Find(&users).Error

    if err != nil {
        return nil, err
    }

    return users, nil
}

func (r *UserRepository) GetUserByStudentID(studentID string) (*models.User, error) {
	var user models.User
	err := r.DB.
		Where("student_id = ?", studentID).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *UserRepository) AddStoreIDToUser(userID string, storeID string) error {
    result := r.DB.Model(&models.User{}).Where("id = ?", userID).Update("store_id", storeID)
    return result.Error
}

func (r *UserRepository) ChangeUserRole(userID string, newRole string) error {
	result := r.DB.Model(&models.User{}).Where("id = ?", userID).Update("role", newRole)
	return result.Error
}