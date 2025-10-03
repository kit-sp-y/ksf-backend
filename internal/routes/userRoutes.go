package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app *fiber.App, userHandler *handlers.UserHandler) {
	api := app.Group("/api/user")
	api.Post("/change-profile", middleware.AuthRequired, middleware.AllRoles(), userHandler.ChangeProfile)
	api.Get("/store/:id", middleware.AuthRequired, middleware.AllRoles(), userHandler.GetMemberFromStore)
}
