package entity

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Product struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	StoreID     uint           `gorm:"not null" json:"store_id"`
	CategoryID  uint           `gorm:"not null" json:"category_id"`
	Name        string         `gorm:"type:varchar(255);not null" json:"name"`
	Slug        string         `gorm:"type:varchar(255);not null" json:"slug"`
	Price       float64        `gorm:"type:decimal(16,2);not null" json:"price"`
	Stock       int            `gorm:"not null" json:"stock"`
	Description string         `gorm:"type:text" json:"description"`
	ImageUrl    string         `gorm:"type:varchar(255)" json:"image_url"`
	Category    Category       `json:"category"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
