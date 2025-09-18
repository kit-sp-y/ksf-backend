package handlers

import (
	"context"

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
	validationReq := utils.RegisterValidationRequest{
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
		StudentID:   req.StudentID,
	}
	if err := utils.ValidateRegisterRequest(validationReq); err != nil {
		return err
	}

	err := h.authService.Register(ctx, req)
	if err != nil {
		return err
	}
	return nil
}
