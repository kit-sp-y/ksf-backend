package repository

import (
	"context"
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/responses"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services/mappers"
	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, userRegister *models.User) error
	FindByEmail(ctx context.Context, email string) (*responses.UserResponse, error)
	FindByStudentID(ctx context.Context, studentID string) (*responses.UserResponse, error)
	FindByPhoneNumber(ctx context.Context, phoneNumber string) (*responses.UserResponse, error)
	FindByName(ctx context.Context, name string) (*responses.UserResponse, error)
}

type repository struct {
	db *gorm.DB
}

func (r *repository) Create(ctx context.Context, userRegister *models.User) error {
	model, err := mappers.FromUserToModel(userRegister)
	if model == nil {
		return err
	}

	result := r.db.WithContext(ctx).Create(model)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *repository) FindByEmail(ctx context.Context, email string) (*responses.UserResponse, error) {
	var user models.User
	result := r.db.WithContext(ctx).Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func (r *repository) FindByStudentID(ctx context.Context, studentID string) (*responses.UserResponse, error) {
	var user models.User
	result := r.db.WithContext(ctx).Where("student_id = ?", studentID).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func (r *repository) FindByPhoneNumber(ctx context.Context, phoneNumber string) (*responses.UserResponse, error) {
	var user models.User
	result := r.db.WithContext(ctx).Where("phone_number = ?", phoneNumber).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func (r *repository) FindByName(ctx context.Context, name string) (*responses.UserResponse, error) {
	var user models.User
	result := r.db.WithContext(ctx).Where("name = ?", name).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return mappers.ToUserResponse(&user), nil
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}
