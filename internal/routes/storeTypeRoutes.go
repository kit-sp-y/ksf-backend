package routes

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
    "github.com/gofiber/fiber/v2"
)

func StoreTypeRoutes(app *fiber.App, storeTypeHandler *handlers.StoreTypeHandler) {
    api := app.Group("/api/store-types")
    
    api.Get("/", storeTypeHandler.GetStoreTypes)
	api.Post("/", middleware.AuthRequired, middleware.AdminOnly(), storeTypeHandler.CreateStoreType)
    api.Delete("/:id", middleware.AuthRequired, middleware.AdminOnly(), storeTypeHandler.DeleteStoreType)
    api.Put("/:id", middleware.AuthRequired, middleware.AdminOnly(), storeTypeHandler.UpdateStoreType)
}