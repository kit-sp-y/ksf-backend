package handlers

import (
    "context"

    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
    "github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
    Service *services.AuthService
}

type AuthHandlerInterface interface {
    Register(ctx context.Context, req *requests.RegisterRequest) error
    Login(c *fiber.Ctx) error
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
    return &AuthHandler{
        Service: authService,
    }
}

func (h *AuthHandler) Register(ctx context.Context, req *requests.RegisterRequest) error {
    validationReq := utils.RegisterValidationRequest{
        Email:       req.Email,
        PhoneNumber: req.PhoneNumber,
        StudentID:   req.StudentID,
    }
    if err := utils.ValidateRegisterRequest(validationReq); err != nil {
        return err
    }

    err := h.Service.Register(ctx, req)
    if err != nil {
        return err
    }
    return nil
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
    var req requests.LoginRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
    }

    res, err := h.Service.Login(req.Email, req.Password)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(fiber.StatusOK).JSON(res)
}