package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type FacultiesHandler struct {
	Service *services.FacultiesService
}

func (h *FacultiesHandler) GetFaculties(c *fiber.Ctx) error {
	faculties, err := h.Service.GetFaculties()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(faculties)
}
