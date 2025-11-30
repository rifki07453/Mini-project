package entity

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID                 uint                `gorm:"primaryKey" json:"id"`
	UserID             uint                `gorm:"not null" json:"user_id"`
	AddressID          uint                `gorm:"not null" json:"alamat_pengiriman"`
	TotalPrice         float64             `gorm:"type:decimal(16,2);not null" json:"harga_total"`
	Invoice            string              `gorm:"type:varchar(50);not null" json:"kode_invoice"`
	PaymentMethod      string              `gorm:"type:varchar(50);not null" json:"method_bayar"`
	Status             string              `gorm:"type:varchar(20);default:'pending'" json:"status"`
	TransactionDetails []TransactionDetail `json:"transaction_details,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	DeletedAt          gorm.DeletedAt      `gorm:"index" json:"-"`
}

type TransactionDetail struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	TransactionID uint       `gorm:"not null" json:"id_trx"`
	ProductID     uint       `gorm:"not null" json:"id_log_produk"` // ERD says id_log_produk FK
	StoreID       uint       `gorm:"not null" json:"id_toko"`
	Quantity      int        `gorm:"not null" json:"kuantitas"`
	TotalPrice    float64    `gorm:"type:decimal(16,2);not null" json:"harga_total"`
	ProductLogID  uint       `gorm:"not null" json:"-"` // Helper for GORM, but ERD links via id_log_produk
	ProductLog    ProductLog `json:"product_log" gorm:"foreignKey:ProductLogID"`
}

type ProductLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProductID     uint      `gorm:"not null" json:"id_produk"`
	StoreID       uint      `gorm:"not null" json:"id_toko"`
	CategoryID    uint      `gorm:"not null" json:"id_category"`
	Name          string    `gorm:"type:varchar(255);not null" json:"nama_produk"`
	Slug          string    `gorm:"type:varchar(255);not null" json:"slug"`
	ResellerPrice float64   `gorm:"type:decimal(16,2);not null" json:"harga_reseller"`
	ConsumerPrice float64   `gorm:"type:decimal(16,2);not null" json:"harga_konsumen"`
	Description   string    `gorm:"type:text" json:"deskripsi"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
