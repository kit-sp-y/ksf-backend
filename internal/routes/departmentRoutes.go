package routes

import (
    "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/handlers"
    "github.com/gofiber/fiber/v2"
)

func DepartmentsRoutes(app *fiber.App, departmentsHandler *handlers.DepartmentsHandler) {
    departments := app.Group("/api")
    departments.Get("/departments", departmentsHandler.GetAllDepartments)
    departments.Get("/departments/by-faculty", departmentsHandler.GetDepartmentsByFacultiesId)
}