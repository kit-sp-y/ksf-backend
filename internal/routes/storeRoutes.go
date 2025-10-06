package routes

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
    "github.com/gofiber/fiber/v2"
)

func StoreRoutes(app *fiber.App, storeHandler *handlers.StoreHandler) {

	stores := app.Group("/api")
	stores.Post("/stores-have-booth", storeHandler.GetStoresHaveBooth)
	stores.Post("/stores-no-booth", middleware.AuthRequired, middleware.AllRoles(), storeHandler.GetStoresNoBooth)
	stores.Get("/stores/:id", storeHandler.GetStoreById)
	stores.Post("/create-store", middleware.AuthRequired, middleware.AllRoles(), storeHandler.CreateStore)

	stores.Post("/stores", middleware.AuthRequired, middleware.AdminOnly(), storeHandler.GetAllStores)
	stores.Patch("/stores/:id", middleware.AuthRequired, middleware.AdminOnly(), storeHandler.UpdateStoreSuspension)

	stores.Patch("/stores/:id/change-profile", middleware.AuthRequired, middleware.AdminAndManager(), storeHandler.ChangeStoreProfile)
	stores.Put("/stores/:id", middleware.AuthRequired, middleware.AllRoles(), storeHandler.UpdateStore)

}