package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type DashboardHandler struct {
	Service *services.DashboardService
}

func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{Service: service}
}

func (h *DashboardHandler) GetProductTypePercentPerStore(c *fiber.Ctx) error {
	result, err := h.Service.GetProductTypePercentPerStore()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get product type percent per store",
		})
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

func (h *DashboardHandler) GetFacultyPercent(c *fiber.Ctx) error {
	result, err := h.Service.GetFacultyPercent()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get faculty percent",
		})
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

func (h *DashboardHandler) GetYearAmount(c *fiber.Ctx) error {
	result, err := h.Service.GetYearAmount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get year amount",
		})
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

func (h *DashboardHandler) GetDashboardData(c *fiber.Ctx) error {
	result, err := h.Service.GetDashboardData()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get dashboard data",
		})
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

