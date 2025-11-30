package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"encoding/json"
	"fmt"
	"net/http"
)

type RegionUsecase interface {
	GetProvinces() ([]dto.Province, error)
	GetCities(provinceID string) ([]dto.City, error)
	GetProvinceDetail(provinceID string) (*dto.Province, error)
	GetCityDetail(cityID string) (*dto.City, error)
}

type regionUsecase struct{}

func NewRegionUsecase() RegionUsecase {
	return &regionUsecase{}
}

func (u *regionUsecase) GetProvinces() ([]dto.Province, error) {
	resp, err := http.Get("https://www.emsifa.com/api-wilayah-indonesia/api/provinces.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch provinces: %s", resp.Status)
	}

	var provinces []dto.Province
	if err := json.NewDecoder(resp.Body).Decode(&provinces); err != nil {
		return nil, err
	}

	return provinces, nil
}

func (u *regionUsecase) GetCities(provinceID string) ([]dto.City, error) {
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/regencies/%s.json", provinceID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch cities: %s", resp.Status)
	}

	var cities []dto.City
	if err := json.NewDecoder(resp.Body).Decode(&cities); err != nil {
		return nil, err
	}

	return cities, nil
}

func (u *regionUsecase) GetProvinceDetail(provinceID string) (*dto.Province, error) {
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/province/%s.json", provinceID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch province detail: %s", resp.Status)
	}

	var province dto.Province
	if err := json.NewDecoder(resp.Body).Decode(&province); err != nil {
		return nil, err
	}

	return &province, nil
}

func (u *regionUsecase) GetCityDetail(cityID string) (*dto.City, error) {
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/regency/%s.json", cityID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch city detail: %s", resp.Status)
	}

	var city dto.City
	if err := json.NewDecoder(resp.Body).Decode(&city); err != nil {
		return nil, err
	}

	return &city, nil
}
