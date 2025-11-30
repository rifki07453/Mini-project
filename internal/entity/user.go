package entity

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	Email     string         `gorm:"type:varchar(255);unique;not null" json:"email"`
	Phone     string         `gorm:"type:varchar(20);unique;not null" json:"phone"`
	Password  string         `gorm:"type:varchar(255);not null" json:"-"`
	IsAdmin   bool           `gorm:"default:false" json:"is_admin"`
	Store     *Store         `json:"store,omitempty"`
	Addresses []Address      `json:"addresses,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
