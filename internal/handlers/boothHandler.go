package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type BoothHandler struct {
	Service *services.BoothService
}

func NewBoothHandler(service *services.BoothService) *BoothHandler {
	return &BoothHandler{Service: service}
}

func (h *BoothHandler) DeleteAllBooths(c *fiber.Ctx) error {
	if err := h.Service.DeleteAllBooths(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not delete all booths",
		})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *BoothHandler) CreateBooth(c *fiber.Ctx) error {
	var req requests.CreateBoothRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}

	booth, err := h.Service.CreateBooth(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(booth)
}

func (h *BoothHandler) GetAllBooths(c *fiber.Ctx) error {
	booths, err := h.Service.GetAllBooths()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not get booths",
		})
	}
	return c.Status(fiber.StatusOK).JSON(booths)
}

func (h *BoothHandler) CreateBooths(c *fiber.Ctx) error {
	var req requests.CreateBoothsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}

	createdBooths, err := h.Service.CreateBooths(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(createdBooths)
}
