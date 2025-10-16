package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app *fiber.App, userHandler *handlers.UserHandler) {
	api := app.Group("/api/user")
	api.Patch("/change-profile", middleware.AuthRequired, middleware.AllRoles(), userHandler.ChangeProfile)
	api.Get("/store/:id", middleware.AuthRequired, middleware.AllRoles(), userHandler.GetMemberFromStore)
	api.Patch("/store/:id/add", middleware.AuthRequired, middleware.AdminAndManager(), userHandler.AddUserToStore)
	api.Patch("/store/remove", middleware.AuthRequired, middleware.AdminAndManager(), userHandler.RemoveMemberfromStore)
	api.Post("/store/:id/accept-invite", middleware.AuthRequired, middleware.AllRoles(), userHandler.AcceptStoreInvite) //ในกรณีนี้ POST สื่อถึงการ "ดำเนินการ" (accept invite)
	api.Post("/store/:id/reject-invite", middleware.AuthRequired, middleware.AllRoles(), userHandler.RejectStoreInvite)
}
