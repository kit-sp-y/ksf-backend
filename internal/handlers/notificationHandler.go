package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type NotificationHandler struct {
	Service *services.NotificationService
}

func NewNotificationHandler(service *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{Service: service}
}

func (h *NotificationHandler) CreateNotification(c *fiber.Ctx) error {
	var req requests.CreateNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}
	resp, err := h.Service.CreateNotification(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": resp.Message})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *NotificationHandler) GetNotificationsByUserId(c *fiber.Ctx) error {
	userId := c.Params("userId")
	notifications, err := h.Service.GetNotificationsByUserId(userId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get notifications"})
	}
	return c.Status(fiber.StatusOK).JSON(notifications)
}

func (h *NotificationHandler) MarkAsRead(c *fiber.Ctx) error {
	notificationId := c.Params("id")
	if notificationId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "notification id is required",
		})
	}

	if err := h.Service.MarkAsRead(notificationId); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Notification marked as read",
	})
}
