package entity

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID                 uint                `gorm:"primaryKey" json:"id"`
	UserID             uint                `gorm:"not null" json:"user_id"`
	AddressID          uint                `gorm:"not null" json:"address_id"`
	TotalPrice         float64             `gorm:"type:decimal(16,2);not null" json:"total_price"`
	Invoice            string              `gorm:"type:varchar(50);not null" json:"invoice"`
	PaymentMethod      string              `gorm:"type:varchar(50);not null" json:"payment_method"`
	Status             string              `gorm:"type:varchar(20);default:'pending'" json:"status"`
	TransactionDetails []TransactionDetail `json:"transaction_details,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	DeletedAt          gorm.DeletedAt      `gorm:"index" json:"-"`
}

type TransactionDetail struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	TransactionID uint       `gorm:"not null" json:"transaction_id"`
	ProductID     uint       `gorm:"not null" json:"product_id"`
	Quantity      int        `gorm:"not null" json:"quantity"`
	Price         float64    `gorm:"type:decimal(16,2);not null" json:"price"`
	ProductLogID  uint       `gorm:"not null" json:"product_log_id"`
	ProductLog    ProductLog `json:"product_log"`
}

type ProductLog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ProductID   uint      `gorm:"not null" json:"product_id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Slug        string    `gorm:"type:varchar(255);not null" json:"slug"`
	Price       float64   `gorm:"type:decimal(16,2);not null" json:"price"`
	Description string    `gorm:"type:text" json:"description"`
	ImageUrl    string    `gorm:"type:varchar(255)" json:"image_url"`
	StoreName   string    `gorm:"type:varchar(255);not null" json:"store_name"`
	Category    string    `gorm:"type:varchar(255);not null" json:"category"`
	CreatedAt   time.Time `json:"created_at"`
}
