package entity

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"nama_category"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Product struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	StoreID       uint           `gorm:"not null" json:"store_id"`
	CategoryID    uint           `gorm:"not null" json:"category_id"`
	Name          string         `gorm:"type:varchar(255);not null" json:"nama_produk"`
	Slug          string         `gorm:"type:varchar(255);not null" json:"slug"`
	ResellerPrice float64        `gorm:"type:decimal(16,2);not null" json:"harga_reseler"`
	ConsumerPrice float64        `gorm:"type:decimal(16,2);not null" json:"harga_konsumen"`
	Stock         int            `gorm:"not null" json:"stok"`
	Description   string         `gorm:"type:text" json:"deskripsi"`
	Photos        []ProductPhoto `json:"photos,omitempty"`
	Category      Category       `json:"category"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
