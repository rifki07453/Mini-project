package handler

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type AddressHandler struct {
	addressUsecase usecase.AddressUsecase
}

func NewAddressHandler(addressUsecase usecase.AddressUsecase) *AddressHandler {
	return &AddressHandler{addressUsecase}
}

func (h *AddressHandler) Create(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	var req dto.AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	if err := h.addressUsecase.Create(userID, req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Address created successfully"})
}

func (h *AddressHandler) FindAll(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	addresses, err := h.addressUsecase.FindAll(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"data": addresses})
}

func (h *AddressHandler) FindByID(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	id, _ := strconv.Atoi(c.Params("id"))

	address, err := h.addressUsecase.FindByID(userID, uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"data": address})
}

func (h *AddressHandler) Update(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	id, _ := strconv.Atoi(c.Params("id"))

	var req dto.AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	if err := h.addressUsecase.Update(userID, uint(id), req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Address updated successfully"})
}

func (h *AddressHandler) Delete(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	id, _ := strconv.Atoi(c.Params("id"))

	if err := h.addressUsecase.Delete(userID, uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Address deleted successfully"})
}
