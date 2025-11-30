package entity

import (
	"time"

	"gorm.io/gorm"
)

type Store struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"unique;not null" json:"user_id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"nama_toko"`
	Url       string         `gorm:"type:varchar(255)" json:"url"` // Keep as slug
	UrlFoto   string         `gorm:"type:varchar(255)" json:"url_foto"`
	Products  []Product      `json:"products,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Address struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null" json:"user_id"`
	Title      string         `gorm:"type:varchar(255);not null" json:"judul_alamat"`
	Recipient  string         `gorm:"type:varchar(255);not null" json:"nama_penerima"`
	Phone      string         `gorm:"type:varchar(20);not null" json:"no_telp"`
	Detail     string         `gorm:"type:text;not null" json:"detail_alamat"`
	City       string         `gorm:"type:varchar(100);not null" json:"city"`
	Province   string         `gorm:"type:varchar(100)" json:"province"`
	PostalCode string         `gorm:"type:varchar(10)" json:"postal_code"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
