package middleware

import (
	"context"
	"strings"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/models"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/utils"
	"github.com/gofiber/fiber/v2"
)

const (
    RoleAdmin   = string(models.Admin)
    RoleManager = string(models.Store_Manager)
    RoleMember  = string(models.Member)
)

var tokenBlacklistRepo *repository.TokenBlacklistRepository

// InitializeAuthMiddleware sets up the token blacklist repository
func InitializeAuthMiddleware(repo *repository.TokenBlacklistRepository) {
	tokenBlacklistRepo = repo
}

func AuthRequired(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing Authorization header",
		})
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := utils.ParseAccess(tokenStr)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid token",
		})
	}

	// Check if token is blacklisted (if repository is available)
	if tokenBlacklistRepo != nil {
		isBlacklisted, err := tokenBlacklistRepo.IsTokenBlacklisted(context.Background(), claims.TokenID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to validate token",
			})
		}
		if isBlacklisted {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token has been revoked",
			})
		}
	}

	c.Locals("userID", claims.ID)
	c.Locals("role", claims.Role)
	return c.Next()
}

func RoleAuthRequired(allowedRoles []string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, ok := c.Locals("role").(string)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid user role",
			})
		}

		for _, role := range allowedRoles {
			if userRole == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "You do not have permission to perform this action",
		})
	}
}

func AdminOnly() fiber.Handler {
	return RoleAuthRequired([]string{RoleAdmin})
}

func AdminAndManager() fiber.Handler {
	return RoleAuthRequired([]string{RoleAdmin, RoleManager})
}

func AllRoles() fiber.Handler {
	return RoleAuthRequired([]string{RoleAdmin, RoleManager, RoleMember})
}
