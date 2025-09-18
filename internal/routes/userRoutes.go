package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	// "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	// "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app *fiber.App, authHandler *handlers.AuthHandler) {
	// Protected routes
	// Example of a protected route	
	// api.Get("/dashboard", middleware.AuthRequired, middleware.AdminAndManager(), func(c *fiber.Ctx) error {
	// 	userRole := c.Locals("role").(string)
	// 	userID := c.Locals("userID").(string)
	// 	return c.JSON(fiber.Map{
	// 		"message": "Welcome to the admin dashboard!",
	// 		"user_id": userID,
	// 		"role":    userRole,
	// 	})
	// })

}
