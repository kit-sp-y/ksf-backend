package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type StoreTypeHandler struct {
	Service *services.StoreTypeService
}

func NewStoreTypeHandler(service *services.StoreTypeService) *StoreTypeHandler {
	return &StoreTypeHandler{
		Service: service,
	}
}

func (h *StoreTypeHandler) GetStoreTypes(c *fiber.Ctx) error {
	storeTypes, err := h.Service.GetStoreTypes()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get store types",
		})
	}

	return c.Status(fiber.StatusOK).JSON(storeTypes)

}

func (h *StoreTypeHandler) DeleteStoreType(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.Service.DeleteStoreType(id, req.Reason); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type UpdateStoreTypeRequest struct {
	Name string `json:"name"`
}

func (h *StoreTypeHandler) UpdateStoreType(c *fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateStoreTypeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.Service.UpdateStoreType(id, req.Name); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

type CreateStoreTypeRequest struct {
	Name string `json:"name"`
}

func (h *StoreTypeHandler) CreateStoreType(c *fiber.Ctx) error {
	var req CreateStoreTypeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	storeType, err := h.Service.CreateStoreType(req.Name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(storeType)
}
