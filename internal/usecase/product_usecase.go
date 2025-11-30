package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
	"Rakamin_Mini_Project/pkg/utils"
	"errors"
)

type ProductUsecase interface {
	Create(userID uint, req dto.ProductRequest, imagePath string) error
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

func (u *productUsecase) Create(userID uint, req dto.ProductRequest, imagePath string) error {
	// Get user's store
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	// Note: In real app, we should preload Store. Assuming FindByID preloads or we fetch Store separately.
	// My FindByID implementation in UserRepository currently does NOT preload Store. I should fix that or fetch Store.
	// Actually, User struct has Store *Store. But GORM needs Preload.
	// Let's assume I'll fix UserRepository or fetch Store here.
	// For now, let's just fetch Store by UserID if I had StoreRepository, or update UserRepository.
	// I'll update UserRepository to Preload Store.

	if user.Store == nil {
		return errors.New("user does not have a store")
	}

	product := &entity.Product{
		StoreID:     user.Store.ID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Slug:        utils.GenerateSlug(req.Name),
		Price:       req.Price,
		Stock:       req.Stock,
		Description: req.Description,
		ImageUrl:    imagePath,
	}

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
	product.Name = req.Name
	product.Slug = utils.GenerateSlug(req.Name)
	product.Price = req.Price
	product.Stock = req.Stock
	product.Description = req.Description
	if imagePath != "" {
		product.ImageUrl = imagePath
	}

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
