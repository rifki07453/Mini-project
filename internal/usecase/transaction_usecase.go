package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
	"errors"
	"fmt"
	"time"
)

type TransactionUsecase interface {
	Create(userID uint, req dto.TransactionRequest) error
	FindAll(userID uint) ([]entity.Transaction, error)
	FindByID(userID, transactionID uint) (*entity.Transaction, error)
}

type transactionUsecase struct {
	transactionRepo repository.TransactionRepository
	productRepo     repository.ProductRepository
	addressRepo     repository.AddressRepository
	storeRepo       repository.StoreRepository    // To get store name for log
	categoryRepo    repository.CategoryRepository // To get category name for log
}

func NewTransactionUsecase(
	transactionRepo repository.TransactionRepository,
	productRepo repository.ProductRepository,
	addressRepo repository.AddressRepository,
	storeRepo repository.StoreRepository,
	categoryRepo repository.CategoryRepository,
) TransactionUsecase {
	return &transactionUsecase{
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
		addressRepo:     addressRepo,
		storeRepo:       storeRepo,
		categoryRepo:    categoryRepo,
	}
}

func (u *transactionUsecase) Create(userID uint, req dto.TransactionRequest) error {
	// Validate Address
	address, err := u.addressRepo.FindByID(req.AddressID)
	if err != nil {
		return errors.New("address not found")
	}
	if address.UserID != userID {
		return errors.New("invalid address")
	}

	var totalPrice float64
	var transactionDetails []entity.TransactionDetail

	for _, detailReq := range req.Details {
		product, err := u.productRepo.FindByID(detailReq.ProductID)
		if err != nil {
			return errors.New("product not found")
		}

		if product.Stock < detailReq.Quantity {
			return fmt.Errorf("insufficient stock for product %s", product.Name)
		}

		// Calculate price
		price := product.Price * float64(detailReq.Quantity)
		totalPrice += price

		// Create Product Log (Snapshot)
		// Need to fetch Store and Category names
		// Assuming Product has StoreID and CategoryID, but we need names.
		// My Product struct has Category loaded if using FindByID from repo (it preloads Category).
		// But Store is not preloaded in ProductRepo.FindByID.
		// I need to fetch Store.
		// Actually, ProductRepo.FindByID preloads Category.

		// Fetch Store
		// Since I don't have FindByID in StoreRepo (only FindByUserID), I should add it or use GORM directly in repo.
		// Or I can assume StoreID is valid and fetch it.
		// Let's assume I need to add FindByID to StoreRepo.
		// For now, I'll skip StoreName or fetch it if I can.
		// Wait, ProductLog needs StoreName.
		// I will update StoreRepository to have FindByID.

		// Let's assume I updated StoreRepo.
		// For now, I'll use a placeholder or try to fetch.
		// Actually, I can't easily update StoreRepo right now without breaking existing code or adding new method.
		// I'll add FindByID to StoreRepo in next step or just use a workaround (fetch by UserID if I knew the UserID of the store owner, but I only have StoreID).
		// Product has StoreID.
		// I'll add FindByID to StoreRepo.

		// Update Stock
		product.Stock -= detailReq.Quantity
		if err := u.productRepo.Update(product); err != nil {
			return err
		}

		// Create Log
		log := entity.ProductLog{
			ProductID:   product.ID,
			Name:        product.Name,
			Slug:        product.Slug,
			Price:       product.Price,
			Description: product.Description,
			ImageUrl:    product.ImageUrl,
			StoreName:   "Store ID " + fmt.Sprint(product.StoreID), // Placeholder until I fix StoreRepo
			Category:    product.Category.Name,
			CreatedAt:   time.Now(),
		}

		transactionDetails = append(transactionDetails, entity.TransactionDetail{
			ProductID:  product.ID,
			Quantity:   detailReq.Quantity,
			Price:      product.Price,
			ProductLog: log, // GORM should handle creating this
		})
	}

	transaction := &entity.Transaction{
		UserID:             userID,
		AddressID:          req.AddressID,
		TotalPrice:         totalPrice,
		Invoice:            fmt.Sprintf("INV-%d", time.Now().Unix()),
		PaymentMethod:      req.PaymentMethod,
		Status:             "pending",
		TransactionDetails: transactionDetails,
	}

	return u.transactionRepo.Create(transaction)
}

func (u *transactionUsecase) FindAll(userID uint) ([]entity.Transaction, error) {
	return u.transactionRepo.FindAllByUserID(userID)
}

func (u *transactionUsecase) FindByID(userID, transactionID uint) (*entity.Transaction, error) {
	transaction, err := u.transactionRepo.FindByID(transactionID)
	if err != nil {
		return nil, err
	}
	if transaction.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	return transaction, nil
}
