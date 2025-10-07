package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func BoothRoutes(app *fiber.App, boothHandler *handlers.BoothHandler) {
	api := app.Group("/api/booths")

	api.Get("/all", middleware.AuthRequired, middleware.AdminOnly(), boothHandler.GetAllBooths)
	api.Post("/", middleware.AuthRequired, middleware.AdminOnly(), boothHandler.CreateBooth)
	api.Post("/bulk", middleware.AuthRequired, middleware.AdminOnly(), boothHandler.CreateBooths)
	api.Delete("/delete-all", middleware.AuthRequired, middleware.AdminOnly(), boothHandler.DeleteAllBooths)

	api.Post("/assign", middleware.AuthRequired, middleware.AdminOnly(), boothHandler.AssignBoothToStore)
	api.Post("/accept", middleware.AuthRequired, boothHandler.AcceptBooth)
	api.Post("/reject", middleware.AuthRequired, boothHandler.RejectBooth)
	api.Get("/store/:storeId", middleware.AuthRequired, boothHandler.GetBoothsByStoreId)
}
