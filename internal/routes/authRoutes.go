package routes

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"

    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
    "github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *fiber.App, authHandler *handlers.AuthHandler) {

    auth := app.Group("/api/auth")
	auth.Post("/login", authHandler.Login)
    auth.Post("/register", func(c *fiber.Ctx) error {
        var req requests.RegisterRequest
        if err := c.BodyParser(&req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "Cannot parse JSON",
            })
        }

        if req.StudentID == "" || req.Email == "" || req.Name == "" || req.PasswordHash == "" {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing required fields"})
        }

        if err := authHandler.Register(c.Context(), &req); err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "error": err.Error(),
            })
        }

        return c.Status(fiber.StatusCreated).JSON(fiber.Map{
            "message": "User registered successfully",
        })
    })
}