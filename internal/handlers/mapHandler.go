package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type MapHandler struct {
	Service *services.MapService
}

func NewMapHandler(service *services.MapService) *MapHandler {
	return &MapHandler{Service: service}
}

func (h *MapHandler) GetMaps(c *fiber.Ctx) error {
	maps, err := h.Service.GetMaps()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ไม่สามารถดึงข้อมูลแผนที่ได้",
		})
	}
	return c.Status(fiber.StatusOK).JSON(maps)
}

func (h *MapHandler) CreateMap(c *fiber.Ctx) error {
	var req requests.CreateMapRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ข้อมูลไม่ถูกต้อง",
		})
	}
	mapResp, err := h.Service.CreateMap(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ไม่สามารถสร้างแผนที่ได้",
		})
	}
	return c.Status(fiber.StatusCreated).JSON(mapResp)
}
