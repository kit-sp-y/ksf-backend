package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/gofiber/fiber/v2"
)

func DashboardRoutes(app *fiber.App, dashboardHandler *handlers.DashboardHandler) {
	api := app.Group("/api/dashboard")
	api.Get("/product-type-percent", dashboardHandler.GetProductTypePercentPerStore)
}
