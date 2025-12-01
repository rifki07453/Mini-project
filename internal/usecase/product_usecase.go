package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
	"Rakamin_Mini_Project/pkg/utils"
	"errors"
)

type ProductUsecase interface {
	Create(userID uint, req dto.ProductRequest, imagePaths []string) error
	FindAll(filter dto.ProductFilter) ([]entity.Product, int64, error)
	FindByID(id uint) (*entity.Product, error)
	Update(userID, productID uint, req dto.ProductRequest, imagePath string) error
	Delete(userID, productID uint) error
}

type productUsecase struct {
	productRepo repository.ProductRepository
	userRepo    repository.UserRepository
}

func NewProductUsecase(productRepo repository.ProductRepository, userRepo repository.UserRepository) ProductUsecase {
	return &productUsecase{productRepo, userRepo}
}

func (u *productUsecase) Create(userID uint, req dto.ProductRequest, imagePaths []string) error {

	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	if user.Store == nil {
		return errors.New("user does not have a store")
	}

	// Prepare photos
	var photos []entity.ProductPhoto
	for _, path := range imagePaths {
		photos = append(photos, entity.ProductPhoto{
			Url: path,
		})
	}

	product := &entity.Product{
		StoreID:       user.Store.ID,
		CategoryID:    req.CategoryID,
		Name:          req.Name,
		Slug:          utils.GenerateSlug(req.Name),
		ResellerPrice: req.ResellerPrice,
		ConsumerPrice: req.ConsumerPrice,
		Stock:         req.Stock,
		Description:   req.Description,
		Photos:        photos,
	}

	// Create product
	return u.productRepo.Create(product)
}

func (u *productUsecase) FindAll(filter dto.ProductFilter) ([]entity.Product, int64, error) {
	filterMap := map[string]interface{}{
		"name":        filter.Name,
		"category_id": filter.CategoryID,
		"store_id":    filter.StoreID,
		"min_price":   filter.MinPrice,
		"max_price":   filter.MaxPrice,
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	pagination := map[string]int{
		"limit":  limit,
		"offset": offset,
	}

	return u.productRepo.FindAll(filterMap, pagination)
}

func (u *productUsecase) FindByID(id uint) (*entity.Product, error) {
	return u.productRepo.FindByID(id)
}

func (u *productUsecase) Update(userID, productID uint, req dto.ProductRequest, imagePath string) error {
	product, err := u.productRepo.FindByID(productID)
	if err != nil {
		return err
	}

	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	if user.Store == nil || product.StoreID != user.Store.ID {
		return errors.New("unauthorized")
	}

	product.CategoryID = req.CategoryID
	product.CategoryID = req.CategoryID
	product.Name = req.Name
	product.Slug = utils.GenerateSlug(req.Name)
	product.ResellerPrice = req.ResellerPrice
	product.ConsumerPrice = req.ConsumerPrice
	product.Stock = req.Stock
	product.Description = req.Description
	if imagePath != "" {
		// Append new photo
		product.Photos = append(product.Photos, entity.ProductPhoto{
			Url: imagePath,
		})
	}

	// Update product
	return u.productRepo.Update(product)
}

func (u *productUsecase) Delete(userID, productID uint) error {
	product, err := u.productRepo.FindByID(productID)
	if err != nil {
		return err
	}

	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	if user.Store == nil || product.StoreID != user.Store.ID {
		return errors.New("unauthorized")
	}

	return u.productRepo.Delete(productID)
}
