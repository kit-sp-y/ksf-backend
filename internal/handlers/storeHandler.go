package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type StoreHandler struct {
	Service *services.StoreService
}

func (h *StoreHandler) GetStoresHaveBooth(c *fiber.Ctx) error {
	stores, err := h.Service.GetStoresHaveBooth()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}
	return c.Status(fiber.StatusOK).JSON(stores)
}

func (h *StoreHandler) GetStoresNoBooth(c *fiber.Ctx) error {
	stores, err := h.Service.GetStoresNoBooth()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}
	return c.Status(fiber.StatusOK).JSON(stores)
}
