package handlers

import (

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

func (h *KeyHandler) GetKeysUseAndNotUse(c *fiber.Ctx) error {
	used, notUsed, err := h.Service.GetKeysUseAndNotUse()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get keys",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"used": fiber.Map{
			"count": len(used),
			"data":  used,
		},
		"not_used": fiber.Map{
			"count": len(notUsed),
			"data":  notUsed,
		},
	})
}
