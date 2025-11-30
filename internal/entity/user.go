package entity

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"type:varchar(255);not null" json:"nama"`
	Email        string         `gorm:"type:varchar(255);unique;not null" json:"email"`
	Phone        string         `gorm:"type:varchar(20);unique;not null" json:"no_telp"`
	Password     string         `gorm:"type:varchar(255);not null" json:"-"`
	TanggalLahir string         `gorm:"type:varchar(50)" json:"tanggal_lahir"`
	JenisKelamin string         `gorm:"type:varchar(255)" json:"jenis_kelamin"`
	Tentang      string         `gorm:"type:text" json:"tentang"`
	Pekerjaan    string         `gorm:"type:varchar(255)" json:"pekerjaan"`
	IdProvinsi   string         `gorm:"type:varchar(10)" json:"id_provinsi"`
	IdKota       string         `gorm:"type:varchar(10)" json:"id_kota"`
	IsAdmin      bool           `gorm:"default:false" json:"is_admin"`
	Store        *Store         `json:"store,omitempty"`
	Addresses    []Address      `json:"addresses,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
