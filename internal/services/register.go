package services

import (
	"context"
	"errors"
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	repo "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, in *requests.RegisterRequest) error
}

type service struct {
	repo repo.Repository
}

// Register implements Service.
func (s *service) Register(ctx context.Context, in *requests.RegisterRequest) error {
	existEmail, err := s.repo.FindByEmail(ctx, in.Email)
	if err != nil {
		return err
	}
	if existEmail != nil {
		return errors.New("email already exists")
	}

	existStudentID, err := s.repo.FindByStudentID(ctx, in.StudentID)
	if err != nil {
		return err
	}
	if existStudentID != nil {
		return errors.New("student ID already exists")
	}

	existPhoneNumber, err := s.repo.FindByPhoneNumber(ctx, in.PhoneNumber)
	if err != nil {
		return err
	}
	if existPhoneNumber != nil {
		return errors.New("phone number already exists")
	}
	
	existName, err := s.repo.FindByName(ctx, in.Name)
	if err != nil {
		return err
	}
	if existName != nil {
		return errors.New("name already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(in.PasswordHash), bcrypt.DefaultCost)

	if err != nil {
		return errors.New("failed to hash password")
	}

	user := &models.User{
		Id:           uuid.NewString(),
		StudentID:    in.StudentID,
		CreatedAt:    time.Now(),
		Email:        in.Email,
		Name:         in.Name,
		PasswordHash: string(hashedPassword),
		Role:         "member",
		PhoneNumber:  in.PhoneNumber,
		Year:         in.Year,
		DepartmentID: in.DepartmentID,
	}

	err = s.repo.Create(ctx, user)
	if err != nil {
		return errors.New("failed to create user: ")
	}
	return nil
}

func NewService(repo repo.Repository) Service {
	return &service{repo: repo}
}
