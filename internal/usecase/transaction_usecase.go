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
	FindAll(userID uint, limit, offset int) ([]entity.Transaction, int64, error)
	FindByID(userID, transactionID uint) (*entity.Transaction, error)
}

type transactionUsecase struct {
	transactionRepo repository.TransactionRepository
	productRepo     repository.ProductRepository
	addressRepo     repository.AddressRepository
	storeRepo       repository.StoreRepository
	categoryRepo    repository.CategoryRepository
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

		// Calculate price (Using ConsumerPrice as default for transaction)
		price := product.ConsumerPrice * float64(detailReq.Quantity)
		totalPrice += price

		// Update Stock
		product.Stock -= detailReq.Quantity
		if err := u.productRepo.Update(product); err != nil {
			return err
		}

		// Create Log
		log := entity.ProductLog{
			ProductID:     product.ID,
			StoreID:       product.StoreID,
			CategoryID:    product.CategoryID,
			Name:          product.Name,
			Slug:          product.Slug,
			ResellerPrice: product.ResellerPrice,
			ConsumerPrice: product.ConsumerPrice,
			Description:   product.Description,
			CreatedAt:     time.Now(),
		}

		transactionDetails = append(transactionDetails, entity.TransactionDetail{
			ProductID:  product.ID,
			StoreID:    product.StoreID,
			Quantity:   detailReq.Quantity,
			TotalPrice: price, // Total price for this item (qty * price)
			ProductLog: log,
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

func (u *transactionUsecase) FindAll(userID uint, limit, offset int) ([]entity.Transaction, int64, error) {
	return u.transactionRepo.FindAllByUserID(userID, limit, offset)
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
