package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

// KeyRoutes - Route Configuration สำหรับ Key Feature
func KeyRoutes(app *fiber.App, keyHandler handlers.KeyHandlerInterface) {
	api := app.Group("/api/keys")

	api.Get("/", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.GetKeys)
	api.Get("/use-and-not-use", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.GetKeysUseAndNotUse)
	api.Post("/create", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.CreateKeys)
	api.Delete("/delete-all", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.DeleteAllKeys)
	api.Delete("/delete/:id", middleware.AuthRequired, middleware.AdminOnly(), keyHandler.DeleteKeyById)
}
