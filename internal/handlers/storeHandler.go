package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	requests "github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type StoreHandler struct {
	Service *services.StoreService
}

func (h *StoreHandler) GetStoresHaveBooth(c *fiber.Ctx) error {
	var req struct {
		StoreTypes   []string `json:"store_types"`
		ProductTypes []string `json:"product_types"`
	}
	// Try to parse JSON body, if any
	_ = c.BodyParser(&req)
	stores, err := h.Service.GetStoresHaveBooth(req.StoreTypes, req.ProductTypes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
	return c.Status(fiber.StatusOK).JSON(stores)
}

func (h *StoreHandler) GetStoresNoBooth(c *fiber.Ctx) error {
	var req struct {
		StoreTypes   []string `json:"store_types"`
		ProductTypes []string `json:"product_types"`
	}
	_ = c.BodyParser(&req)
	stores, err := h.Service.GetStoresNoBooth(req.StoreTypes, req.ProductTypes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
	return c.Status(fiber.StatusOK).JSON(stores)
}

func (h *StoreHandler) GetStoreById(c *fiber.Ctx) error {
	storeId := c.Params("id")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	store, err := h.Service.GetStoreById(storeId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	if store == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "store not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(store)
}

func (h *StoreHandler) CreateStore(c *fiber.Ctx) error {
	var storeRequest requests.CreateStoreRequest

	if err := c.BodyParser(&storeRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}

	keyRepo := &repository.KeyRepository{DB: h.Service.Repo.DB}
	userRepo := &repository.UserRepository{DB: h.Service.Repo.DB}

	key, err := keyRepo.FindKey(storeRequest.Key)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "รหัสไม่ถูกต้อง",
		})
	}

	if key.IsUsed {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "รหัสนี้ถูกใช้ไปแล้ว",
		})
	}

	err = h.Service.CreateStore(&storeRequest)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	store, err := h.Service.Repo.FindStoreByName(storeRequest.Name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	err = keyRepo.ChangeKeyUsage(storeRequest.Key, store.Id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	user , err := userRepo.GetUserByID(storeRequest.UserId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	user.StoreId = &store.Id
	err = userRepo.UpdateUser(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "ลงทะเบียนร้านค้าสำเร็จ",
	})

}

func (h *StoreHandler) GetAllStores(c *fiber.Ctx) error {
	isSuspendedParam := c.Query("IsSuspended")
	var isSuspended *bool

	if isSuspendedParam != "" {
		if isSuspendedParam == "true" {
			suspended := true
			isSuspended = &suspended
		} else if isSuspendedParam == "false" {
			suspended := false
			isSuspended = &suspended
		}
	}

	stores, err := h.Service.GetAllStores(isSuspended)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}

	return c.Status(fiber.StatusOK).JSON(stores)
}

func (h *StoreHandler) UpdateStoreSuspension(c *fiber.Ctx) error {
	storeId := c.Params("id")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	var req requests.UpdateStoreSuspensionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}

	err := h.Service.UpdateStoreSuspension(storeId, req.IsSuspended)
	if err != nil {
		if err.Error() == "record not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "store not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "store suspension status updated successfully",
	})
}

