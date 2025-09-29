package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/gofiber/fiber/v2"
)

func ProductRoutes(app *fiber.App, productHandler *handlers.ProductHandler) {
	products := app.Group("/api")
	products.Get("/stores/:storeId/products", productHandler.GetProductsByStoreId)
	products.Get("/products/:id", productHandler.GetProductById)
}
