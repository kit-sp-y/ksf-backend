package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func ProductTypeRoutes(app *fiber.App, productTypeHandler *handlers.ProductTypeHandler) {
	api := app.Group("/api/product-types")

	api.Get("/", productTypeHandler.GetProductTypes)
	api.Post("/", middleware.AuthRequired, middleware.AdminOnly(), productTypeHandler.CreateProductType)
	api.Delete("/:id", middleware.AuthRequired, middleware.AdminOnly(), productTypeHandler.DeleteProductType)
	api.Put("/:id", middleware.AuthRequired, middleware.AdminOnly(), productTypeHandler.UpdateProductType)
}
