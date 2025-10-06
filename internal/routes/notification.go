package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func NotificationRoutes(app *fiber.App, notificationHandler *handlers.NotificationHandler) {
	notification := app.Group("/api/notification")
	notification.Post("/create", middleware.AuthRequired,middleware.AdminOnly(), notificationHandler.CreateNotification)
	notification.Get("/user/:userId", middleware.AuthRequired, middleware.AllRoles(), notificationHandler.GetNotificationsByUserId)

	notification.Patch("/:id/read", middleware.AuthRequired, notificationHandler.MarkAsRead)
}
