package middleware

import (
    "strings"

    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("your_secret_key")

const (
    RoleAdmin   = "admin"
    RoleManager = "manager"
    RoleMember  = "member"
)

func AuthRequired(c *fiber.Ctx) error {
    authHeader := c.Get("Authorization")
    if authHeader == "" {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "Missing Authorization header",
        })
    }
    
    tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
    token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        return jwtKey, nil
    })

    if err != nil || !token.Valid {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "Invalid token",
        })
    }

    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "Invalid token claims",
        })
    }

    c.Locals("userID", claims["id"])
    c.Locals("role", claims["role"])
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