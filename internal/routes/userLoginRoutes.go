package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func UserLoginRoutes(app *fiber.App, authHandler *handlers.AuthHandler) {
	auth := app.Group("/api")
	auth.Post("/login", authHandler.Login)

	auth.Get("/Dashboard", middleware.AuthRequired, middleware.RoleAuthRequired([]string{"admin", "manager"}), func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"message": "Welcome to the admin dashboard!"})
    })
}