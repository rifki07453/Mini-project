package handler

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type StoreHandler struct {
	storeUsecase usecase.StoreUsecase
}

func NewStoreHandler(storeUsecase usecase.StoreUsecase) *StoreHandler {
	return &StoreHandler{storeUsecase}
}

func (h *StoreHandler) GetMyStore(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	store, err := h.storeUsecase.GetMyStore(userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"data": store})
}

func (h *StoreHandler) Update(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))

	var req dto.StoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	if err := h.storeUsecase.Update(userID, req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Store updated successfully"})
}
