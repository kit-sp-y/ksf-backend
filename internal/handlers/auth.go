package handlers

import (
	"context"
	"errors"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	user "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"

)

type AuthHandler interface {
	Register(ctx context.Context, req *requests.RegisterRequest) error
}

type authHandler struct {
	authService user.Service
}

func NewAuthHandler(authService user.Service) AuthHandler {
	return &authHandler{
		authService: authService,
	}
}

func (h *authHandler) Register(ctx context.Context, req *requests.RegisterRequest) error {
	if !utils.IsValidEmail(req.Email) {
    return errors.New("invalid email format")
	}
	if !utils.IsValidPhoneNumber(req.PhoneNumber) {
    return errors.New("invalid phone number format")
	}
	if !utils.IsValidStudentID(req.StudentID) {
    return errors.New("invalid student ID format")
	}

	err := h.authService.Register(ctx, req)
	if err != nil {
		return err
	}
	return nil
}

