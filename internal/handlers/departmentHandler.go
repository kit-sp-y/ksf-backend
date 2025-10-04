package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type DepartmentHandler struct {
	Service *services.DepartmentService
}

func NewDepartmentHandler(service *services.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{Service: service}
}

func (h *DepartmentHandler) CreateDepartment(c *fiber.Ctx) error {
	var req requests.CreateDepartmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}
	resp, err := h.Service.CreateDepartment(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *DepartmentHandler) GetDepartmentsByFacultiesId(c *fiber.Ctx) error {
	facultyId := c.Params("facultyId")
	if facultyId == "" || facultyId == "undefined" || facultyId == "null" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "facultyId is required"})
	}
	departments, err := h.Service.GetDepartmentsByFacultiesId(facultyId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(departments)
}


func (h *DepartmentHandler) EditDepartment(c *fiber.Ctx) error {
	id := c.Params("id")
	var req requests.EditDepartmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}
	resp, err := h.Service.EditDepartment(id, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}
