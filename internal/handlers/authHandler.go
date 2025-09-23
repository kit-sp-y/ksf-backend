package handlers

import (
    "context"
    "os"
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

func isProduction() bool {
    return os.Getenv("NODE_ENV") == "production"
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

    err := h.Service.Register(context.Background(), &req)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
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

    res, err := h.Service.Login(req.Email, req.Password)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    // Set refresh token in HTTP-only cookie
    c.Cookie(&fiber.Cookie{
        Name:     "refresh_token",
        Value:    res.RefreshToken,
        Expires:  time.Now().Add(7 * 24 * time.Hour), // 7 days
        HTTPOnly: true,
        Secure:   isProduction(), // true in production, false in development
        SameSite: "Lax",
    })


    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status":       res.Status,
        "message":      res.Message,
        "access_token": res.AccessToken,
    })
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
    refreshToken := c.Cookies("refresh_token")
    if refreshToken == "" {
        return c.Status(401).JSON(fiber.Map{
            "error": "Missing refresh token",
        })
    }
    
    claims, err := utils.ParseRefresh(refreshToken)
    if err != nil {
        return c.Status(401).JSON(fiber.Map{
            "error": "Invalid refresh token",
        })
    }

    user, err := h.Service.GetUserByID(claims.ID)
    if err != nil {
        return c.Status(401).JSON(fiber.Map{
            "error": "User not found",
        })
    }

    // Generate new access token
    newAccessToken, err := utils.GenerateAccessToken(user.Id, string(user.Role))
    if err != nil {
        return c.Status(500).JSON(fiber.Map{
            "error": "Failed to generate new token",
        })
    }

    return c.JSON(fiber.Map{
        "access_token": newAccessToken,
    })
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
    // Clear refresh token cookie
    c.Cookie(&fiber.Cookie{
        Name:     "refresh_token",
        Value:    "",
        Expires:  time.Now().Add(-time.Hour), // Set to past time to delete
        HTTPOnly: true,
        Secure:   isProduction(), // true in production, false in development
        SameSite: "Lax",
    })

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Logged out successfully",
    })
}