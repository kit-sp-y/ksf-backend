package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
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
	id, ok := c.Locals("userID").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "id not found in context",
		})
	}

	err := h.Service.ChangeProfile(id, req.ImageURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "Upload successful",
	})
}

func (h *UserHandler) GetMemberFromStore(c *fiber.Ctx) error {
	storeID := c.Params("id")
	if storeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	res, err := h.Service.GetMemberFromStore(storeID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"users": res.Users,
	})
}

func (h *UserHandler) AddUserToStore(c *fiber.Ctx) error {
	storeID := c.Params("id")
	if storeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	var req requests.AddUserToStoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	err := h.Service.AddUserToStore(storeID, req.Email)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"message": "Send invite to user successful",
	})
}

func (h *UserHandler) RemoveMemberfromStore(c *fiber.Ctx) error {
	var req requests.RemoveUserFromStoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	err := h.Service.RemoveUserFromStore(req.Id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"message": "Remove user from store successful",
	})
}

func (h *UserHandler) AcceptStoreInvite(c *fiber.Ctx) error {
	storeID := c.Params("id")
	if storeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	var req struct {
		UserId         string `json:"user_id"`
		NotificationId string `json:"notification_id"`
	}
	if err := c.BodyParser(&req); err != nil || req.UserId == "" || req.NotificationId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id and notification_id are required"})
	}

	err := h.Service.AcceptStoreInvite(req.UserId, storeID, req.NotificationId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"message": "Accept store invite successful",
	})
}

func (h *UserHandler) RejectStoreInvite(c *fiber.Ctx) error {
	storeID := c.Params("id")
	if storeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	var req struct {
		NotificationId string `json:"notification_id"`
		UserId         string `json:"user_id"`
	}
	if err := c.BodyParser(&req); err != nil || req.NotificationId == "" || req.UserId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "notification_id and user_id are required"})
	}

	err := h.Service.RejectStoreInvite(req.NotificationId, storeID, req.UserId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"message": "Reject store invite successful",
	})
}
