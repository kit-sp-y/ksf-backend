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
