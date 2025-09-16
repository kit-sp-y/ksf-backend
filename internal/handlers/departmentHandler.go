package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type DepartmentsHandler struct {
	Service *services.DepartmentService
}

func (h *DepartmentsHandler) GetAllDepartments(c *fiber.Ctx) error {
	departments, err := h.Service.GetAllDepartments()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(departments)
}

func (h *DepartmentsHandler) GetDepartmentsByFacultiesId(c *fiber.Ctx) error {
	facultyId := c.Query("facultyId")
	if facultyId == "" || facultyId == "undefined" || facultyId == "null" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "facultyId is required"})
	}
	departments, err := h.Service.GetDepartmentsByFacultiesId(facultyId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(departments)
}
