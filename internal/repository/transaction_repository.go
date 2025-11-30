package repository

import (
	"Rakamin_Mini_Project/internal/entity"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *entity.Transaction) error
	FindAllByUserID(userID uint, limit, offset int) ([]entity.Transaction, int64, error)
	FindByID(id uint) (*entity.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db}
}

func (r *transactionRepository) Create(transaction *entity.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *transactionRepository) FindAllByUserID(userID uint, limit, offset int) ([]entity.Transaction, int64, error) {
	var transactions []entity.Transaction
	var total int64

	err := r.db.Model(&entity.Transaction{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Preload("TransactionDetails").Preload("TransactionDetails.ProductLog").
		Where("user_id = ?", userID).
		Limit(limit).Offset(offset).
		Find(&transactions).Error
	return transactions, total, err
}

func (r *transactionRepository) FindByID(id uint) (*entity.Transaction, error) {
	var transaction entity.Transaction
	err := r.db.Preload("TransactionDetails").Preload("TransactionDetails.ProductLog").First(&transaction, id).Error
	return &transaction, err
}
