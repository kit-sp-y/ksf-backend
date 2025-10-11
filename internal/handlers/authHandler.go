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
	return &AuthHandler{
		Service: authService,
	}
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

	// ใส่ timeout กัน handler แขวนเมื่อ DB ช้า
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	err := h.Service.Register(ctx, &req)
	if err != nil {
		// ถ้าเป็นเคสข้อมูลซ้ำ ให้ตอบ 409; อื่น ๆ เป็น 500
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

	// ใช้ utility function สำหรับ set cookie
	utils.SetRefreshTokenCookie(c, refreshToken)

	// Return user info ด้วย
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":       res.Status,
		"message":      res.Message,
		"access_token": res.AccessToken,
		"user":         res.User,
	})
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	refreshToken := utils.GetRefreshTokenFromCookie(c)
	if refreshToken == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing refresh token",
		})
	}

	// ใช้ RefreshTokenWithRotation ที่มีการ blacklist และ rotate token
	res, newRefreshToken, err := h.Service.RefreshTokenWithRotation(context.Background(), refreshToken)
	if err != nil {
		// Clear invalid cookie
		utils.ClearRefreshTokenCookie(c)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Set new refresh token cookie
	utils.SetRefreshTokenCookie(c, newRefreshToken)

	return c.JSON(res)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Get refresh token for blacklisting
	refreshToken := utils.GetRefreshTokenFromCookie(c)

	// Blacklist the refresh token server-side
	if err := h.Service.Logout(context.Background(), refreshToken); err != nil {
		// Log the error but don't fail the logout
		// User experience should not be affected by server-side cleanup failures
	}

	// Clear refresh token cookie
	utils.ClearRefreshTokenCookie(c)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}
