package routes

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
    "github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *fiber.App, authHandler *handlers.AuthHandler) {
    auth := app.Group("/api/auth")
    auth.Post("/login", authHandler.Login)
    auth.Post("/register", authHandler.Register)
    auth.Post("/refresh", authHandler.RefreshToken)
        auth.Post("/logout", authHandler.Logout)
}