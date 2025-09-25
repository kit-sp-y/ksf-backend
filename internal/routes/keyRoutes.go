package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func KeyRoutes(app *fiber.App, keyHandler *handlers.KeyHandler) {
	api := app.Group("/api/keys")

	api.Get("/", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.GetKeys)
	 api.Get("/status", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.GetKeysByStatus)
}
