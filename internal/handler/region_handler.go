package handler

import (
	"Rakamin_Mini_Project/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type RegionHandler struct {
	regionUsecase usecase.RegionUsecase
}

func NewRegionHandler(regionUsecase usecase.RegionUsecase) *RegionHandler {
	return &RegionHandler{regionUsecase}
}

func (h *RegionHandler) GetProvinces(c *fiber.Ctx) error {
	provinces, err := h.regionUsecase.GetProvinces()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch provinces",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Success fetch provinces",
		"errors":  nil,
		"data":    provinces,
	})
}

func (h *RegionHandler) GetCities(c *fiber.Ctx) error {
	provinceID := c.Params("province_id")
	if provinceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Province ID is required",
			"errors":  []string{"Province ID is required"},
			"data":    nil,
		})
	}

	cities, err := h.regionUsecase.GetCities(provinceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch cities",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Success fetch cities",
		"errors":  nil,
		"data":    cities,
	})
}

func (h *RegionHandler) GetProvinceDetail(c *fiber.Ctx) error {
	provinceID := c.Params("province_id")
	if provinceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Province ID is required",
			"errors":  []string{"Province ID is required"},
			"data":    nil,
		})
	}

	province, err := h.regionUsecase.GetProvinceDetail(provinceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch province detail",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Success fetch province detail",
		"errors":  nil,
		"data":    province,
	})
}

func (h *RegionHandler) GetCityDetail(c *fiber.Ctx) error {
	cityID := c.Params("city_id")
	if cityID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "City ID is required",
			"errors":  []string{"City ID is required"},
			"data":    nil,
		})
	}

	city, err := h.regionUsecase.GetCityDetail(cityID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to fetch city detail",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Success fetch city detail",
		"errors":  nil,
		"data":    city,
	})
}
