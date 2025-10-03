package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func FacultiesRoutes(app *fiber.App, facultiesHandler *handlers.FacultiesHandler) {
	faculties := app.Group("/api/faculties")
	faculties.Get("/", facultiesHandler.GetFaculties)
	faculties.Post("/create", middleware.AuthRequired, middleware.AdminOnly(), facultiesHandler.CreateFaculties)
	faculties.Put("/update/:id", middleware.AuthRequired, middleware.AdminOnly(), facultiesHandler.EditFaculties)
}
