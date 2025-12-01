package handler

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/usecase"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type ProductHandler struct {
	productUsecase usecase.ProductUsecase
}

func NewProductHandler(productUsecase usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{productUsecase}
}

func (h *ProductHandler) Create(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))

	var req dto.ProductRequest
	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	// Handle file uploads
	form, err := c.MultipartForm()
	var imagePaths []string
	if err == nil {
		files := form.File["photos"]
		for _, file := range files {
			filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
			imagePath := fmt.Sprintf("uploads/%s", filename)
			if err := c.SaveFile(file, imagePath); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Failed to save image"})
			}
			imagePaths = append(imagePaths, imagePath)
		}
	}

	// Create product
	if err := h.productUsecase.Create(userID, req, imagePaths); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Product created successfully"})
}

func (h *ProductHandler) FindAll(c *fiber.Ctx) error {
	var filter dto.ProductFilter
	// Parse query parameters
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid query parameters"})
	}

	// Fetch products
	products, total, err := h.productUsecase.FindAll(filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": products,
		"meta": fiber.Map{
			"total": total,
			"page":  filter.Page,
			"limit": filter.Limit,
		},
	})
}

func (h *ProductHandler) FindByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	product, err := h.productUsecase.FindByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"data": product})
}

func (h *ProductHandler) Update(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	id, _ := strconv.Atoi(c.Params("id"))

	var req dto.ProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	file, err := c.FormFile("image")
	var imagePath string
	if err == nil {
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		imagePath = fmt.Sprintf("uploads/%s", filename)
		if err := c.SaveFile(file, imagePath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "Failed to save image"})
		}
	}

	if err := h.productUsecase.Update(userID, uint(id), req, imagePath); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Product updated successfully"})
}

func (h *ProductHandler) Delete(c *fiber.Ctx) error {
	userID := uint(c.Locals("user_id").(float64))
	id, _ := strconv.Atoi(c.Params("id"))

	if err := h.productUsecase.Delete(userID, uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Product deleted successfully"})
}
