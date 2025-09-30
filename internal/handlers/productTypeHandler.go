package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type ProductTypeHandler struct {
	Service *services.ProductTypeService
}

func NewProductTypeHandler(service *services.ProductTypeService) *ProductTypeHandler {
	return &ProductTypeHandler{
		Service: service,
	}
}

func (h *ProductTypeHandler) GetProductTypes(c *fiber.Ctx) error {
	productTypes, err := h.Service.GetProductTypes()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get product types",
		})
	}

	return c.Status(fiber.StatusOK).JSON(productTypes)

}

type UpdateProductTypeRequest struct {
	Name string `json:"name"`
}

func (h *ProductTypeHandler) UpdateProductType(c *fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateProductTypeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.Service.UpdateProductType(id, req.Name); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
