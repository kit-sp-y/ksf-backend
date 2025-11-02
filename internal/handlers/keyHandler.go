package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

// KeyHandlerInterface - Interface สำหรับ Handler Layer
type KeyHandlerInterface interface {
	GetKeys(c *fiber.Ctx) error
	GetKeysUseAndNotUse(c *fiber.Ctx) error
	CreateKeys(c *fiber.Ctx) error
	DeleteAllKeys(c *fiber.Ctx) error
	DeleteKeyById(c *fiber.Ctx) error
}

type KeyHandler struct {
	Service services.KeyServiceInterface
}

// NewKeyHandler - Factory Method สำหรับสร้าง KeyHandler
func NewKeyHandler(service services.KeyServiceInterface) KeyHandlerInterface {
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

func (h *KeyHandler) CreateKeys(c *fiber.Ctx) error {
	var req requests.CreateKeysRequest
	if err := c.BodyParser(&req); err != nil || req.Amount < 1 || req.Amount > 999 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid amount (must be 1-999)",
		})
	}
	keys, err := h.Service.CreateKeysAndReturn(req.Amount)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create keys",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Keys created successfully",
		"keys":    keys,
		"amount":  req.Amount,
	})
}

func (h *KeyHandler) DeleteAllKeys(c *fiber.Ctx) error {
	if err := h.Service.DeleteAllKeys(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete all keys",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "All keys deleted successfully",
	})
}

func (h *KeyHandler) DeleteKeyById(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Please specify the ID of the key to delete",
		})
	}
	if err := h.Service.DeleteKeyById(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete key",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Delete key successfully",
	})
}
