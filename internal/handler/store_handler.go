package handler

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/usecase"
	"fmt"
	"strconv"
	"time"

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

	// Handle file upload
	file, err := c.FormFile("photo")
	var imagePath string
	if err == nil {
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		imagePath = fmt.Sprintf("uploads/%s", filename)
		if err := c.SaveFile(file, imagePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Failed to save image"})
		}
	}

	if err := h.storeUsecase.Update(userID, req, imagePath); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Store updated successfully"})
}

func (h *StoreHandler) FindAll(c *fiber.Ctx) error {
	stores, err := h.storeUsecase.FindAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"data": stores})
}

func (h *StoreHandler) FindByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	store, err := h.storeUsecase.FindByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"data": store})
}
