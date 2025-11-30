package entity

import (
	"time"

	"gorm.io/gorm"
)

type Store struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"unique;not null" json:"user_id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	Url       string         `gorm:"type:varchar(255)" json:"url"`
	Products  []Product      `json:"products,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Address struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"not null" json:"user_id"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Recipient    string         `gorm:"type:varchar(255);not null" json:"recipient"`
	Phone        string         `gorm:"type:varchar(20);not null" json:"phone"`
	Detail       string         `gorm:"type:text;not null" json:"detail"`
	City         string         `gorm:"type:varchar(100);not null" json:"city"`
	Province     string         `gorm:"type:varchar(100);not null" json:"province"`
	PostalCode   string         `gorm:"type:varchar(10);not null" json:"postal_code"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
