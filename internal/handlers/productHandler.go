package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type ProductHandler struct {
	Service *services.ProductService
}

func (h *ProductHandler) GetProductsByStoreId(c *fiber.Ctx) error {
	storeId := c.Params("storeId")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	products, err := h.Service.GetProductsByStoreId(storeId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(products)
}

func (h *ProductHandler) GetProductById(c *fiber.Ctx) error {
	productId := c.Params("id")
	if productId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "product id is required",
		})
	}

	product, err := h.Service.GetProductById(productId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	if product == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "product not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(product)
}
