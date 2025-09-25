package handlers

import (
	"strconv"

	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type KeyHandler struct {
	Service *services.KeyService
}

func NewKeyHandler(service *services.KeyService) *KeyHandler {
	return &KeyHandler{
		Service: service,
	}
}

func (h *KeyHandler) GetKeys(c *fiber.Ctx) error {
	keys, err := h.Service.GetKeys()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get keys",
		})
	}

	return c.Status(fiber.StatusOK).JSON(keys)
}

func (h *KeyHandler) GetKeysByStatus(c *fiber.Ctx) error {
	isUsedStr := c.Query("is_used", "false")
	isUsed, err := strconv.ParseBool(isUsedStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid is_used parameter",
		})
	}

	keys, err := h.Service.GetKeysByStatus(isUsed)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get keys",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"count": len(keys),
		"data":  keys,
	})
}
