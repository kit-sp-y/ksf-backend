package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func MapRoutes(app *fiber.App, mapHandler *handlers.MapHandler) {
	api := app.Group("/api/maps")
	api.Get("/", mapHandler.GetMaps)
	api.Post("/create", middleware.AuthRequired, middleware.AdminOnly(), mapHandler.CreateMap)
	api.Put("/update/:id", middleware.AuthRequired, middleware.AdminOnly(), mapHandler.UpdateMap)
	api.Delete("/delete-all", middleware.AuthRequired, middleware.AdminOnly(), mapHandler.DeleteAllMaps)
	api.Delete("/delete/:id", middleware.AuthRequired, middleware.AdminOnly(), mapHandler.DeleteMapById)
}
