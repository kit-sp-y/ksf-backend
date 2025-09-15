package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/gofiber/fiber/v2"
)

func RegisterFacultiesRoutes(app *fiber.App, facultiesHandler *handlers.FacultiesHandler) {
	faculties := app.Group("/api")
	faculties.Get("/faculties", facultiesHandler.GetFaculties)

}
