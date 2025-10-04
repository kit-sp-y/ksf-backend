package routes

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func DepartmentsRoutes(app *fiber.App, departmentsHandler *handlers.DepartmentHandler) {
	departments := app.Group("/api/departments")
	departments.Get("/by-faculty/:facultyId", departmentsHandler.GetDepartmentsByFacultiesId)
	departments.Post("/create", middleware.AuthRequired, middleware.AdminOnly(), departmentsHandler.CreateDepartment)
	departments.Put("/edit/:id", middleware.AuthRequired, middleware.AdminOnly(), departmentsHandler.EditDepartment)
}
