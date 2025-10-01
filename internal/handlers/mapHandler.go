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

func (h *MapHandler) UpdateMap(c *fiber.Ctx) error {
	id := c.Params("id")
	var req requests.UpdateMapRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ข้อมูลไม่ถูกต้อง",
		})
	}
	mapResp, err := h.Service.UpdateMap(id, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ไม่สามารถแก้ไขแผนที่ได้",
		})
	}
	return c.Status(fiber.StatusOK).JSON(mapResp)
}

func (h *MapHandler) DeleteAllMaps(c *fiber.Ctx) error {
	if err := h.Service.DeleteAllMaps(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ไม่สามารถลบแผนที่ทั้งหมดได้",
		})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *MapHandler) DeleteMapById(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.Service.DeleteMapById(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ไม่สามารถลบแผนที่ได้",
		})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
