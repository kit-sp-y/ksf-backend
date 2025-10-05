package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func NotificationRoutes(app *fiber.App, notificationHandler *handlers.NotificationHandler) {
	notification := app.Group("/api/notifications")
	notification.Post("/create", middleware.AuthRequired, notificationHandler.CreateNotification)
}
