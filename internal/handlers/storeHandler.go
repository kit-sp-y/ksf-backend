package handlers

import (
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/repository"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/requests"
	"github.com/471-68-SE-Classroom/p1-final-project-backend-lnwzagogo/internal/services"
	"github.com/gofiber/fiber/v2"
)

type StoreHandler struct {
	Service *services.StoreService
}

func NewStoreHandler(service *services.StoreService) *StoreHandler {
	return &StoreHandler{Service: service}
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

	err = userRepo.AddStoreIDToUser(storeRequest.UserId, store.Id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	err = userRepo.ChangeUserRole(storeRequest.UserId, "manager")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"store_id": store.Id,
	})

}

func (h *StoreHandler) GetAllStores(c *fiber.Ctx) error {
	var req requests.GetAllStoresRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse JSON"})
	}
	stores, err := h.Service.GetAllStores(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stores)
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

	err := h.Service.UpdateStoreSuspension(storeId, req.IsSuspended, req.Reason)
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

func (h *StoreHandler) UpdateStore(c *fiber.Ctx) error {
	storeId := c.Params("id")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}

	var req requests.UpdateStoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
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

	err = h.Service.UpdateStore(storeId, &req)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "store updated successfully",
	})
}


func (h *StoreHandler) UpdateStoreRandomed(c *fiber.Ctx) error {
	storeId := c.Params("id")
	if storeId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "store id is required",
		})
	}
	var req requests.UpdateStoreRandomedRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}
	err := h.Service.UpdateStoreRandomed(storeId, req.IsRandomed)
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
		"message": "store randomed status updated successfully",
	})
}
