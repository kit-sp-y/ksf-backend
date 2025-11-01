package handlers

import (
	"context"
	"strings"
	"time"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	Service *services.AuthService
}

type AuthHandlerInterface interface {
	Register(c *fiber.Ctx) error
	Login(c *fiber.Ctx) error
	RefreshToken(c *fiber.Ctx) error
	Logout(c *fiber.Ctx) error
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{Service: authService}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req requests.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	validationReq := utils.RegisterValidationRequest{
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
		StudentID:   req.StudentID,
	}
	if err := utils.ValidateRegisterRequest(validationReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	if err := h.Service.Register(ctx, &req); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "already exists") {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req requests.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	res, refreshToken, err := h.Service.Login(req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	// ตั้ง refresh cookie + ออก CSRF cookie
	utils.SetRefreshTokenCookie(c, refreshToken)
	csrf := utils.SetCSRFCookie(c)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":       res.Status,
		"message":      res.Message,
		"access_token": res.AccessToken,
		"user":         res.User,
		"csrf":         csrf,
	})
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	// ป้องกัน CSRF (double-submit)
	if !utils.CheckCSRF(c) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
	}

	rt := utils.GetRefreshTokenFromCookie(c)
	if rt == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing refresh token"})
	}

	res, newRT, err := h.Service.RefreshTokenWithRotation(context.Background(), rt)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid refresh"})
	}

	// ออก refresh cookie ใหม่ (rotation) + ออก CSRF ใหม่
	utils.SetRefreshTokenCookie(c, newRT)
	newCSRF := utils.SetCSRFCookie(c)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":       res.Status,
		"message":      res.Message,
		"access_token": res.AccessToken,
		"user":         res.User,
		"csrf":         newCSRF,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// ป้องกัน CSRF
	if !utils.CheckCSRF(c) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
	}

	refreshToken := utils.GetRefreshTokenFromCookie(c)
	_ = h.Service.Logout(context.Background(), refreshToken)

	utils.ClearRefreshTokenCookie(c)
	utils.ClearCSRFCookie(c)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}
