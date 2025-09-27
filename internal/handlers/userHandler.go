package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	Service *services.UserService
}

func (h *UserHandler) ChangeProfile(c *fiber.Ctx) error {
	var req requests.ChangeProfileRequest 
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	err := h.Service.ChangeProfile(req.StudentID, req.ImageURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	
	return c.JSON(fiber.Map{
		"message":   "Upload successful",
	})
}