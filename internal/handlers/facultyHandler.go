package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type FacultiesHandler struct {
	Service *services.FacultiesService
}

func NewFacultiesHandler(service *services.FacultiesService) *FacultiesHandler {
	return &FacultiesHandler{Service: service}
}

func (h *FacultiesHandler) GetFaculties(c *fiber.Ctx) error {
	faculties, err := h.Service.GetFaculties()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(faculties)
}

func (h *FacultiesHandler) CreateFaculties(c *fiber.Ctx) error {
	var req requests.CreateFacultiesRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}
	resp, err := h.Service.CreateFaculties(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *FacultiesHandler) EditFaculties(c *fiber.Ctx) error {
	id := c.Params("id")
	var req requests.EditFacultiesRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}
	resp, err := h.Service.EditFaculties(id, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}
