package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func MapRoutes(app *fiber.App, mapHandler *handlers.MapHandler) {
	api := app.Group("/api/maps")
	api.Get("/", mapHandler.GetMaps, middleware.AdminOnly(), middleware.AuthRequired)
	api.Post("/create", mapHandler.CreateMap, middleware.AdminOnly(), middleware.AuthRequired)
}
