package repository

import (
	"Rakamin_Mini_Project/internal/entity"

	"gorm.io/gorm"
)

type AddressRepository interface {
	Create(address *entity.Address) error
	FindAllByUserID(userID uint) ([]entity.Address, error)
	FindByID(id uint) (*entity.Address, error)
	Update(address *entity.Address) error
	Delete(id uint) error
}

type addressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &addressRepository{db}
}

func (r *addressRepository) Create(address *entity.Address) error {
	return r.db.Create(address).Error
}

func (r *addressRepository) FindAllByUserID(userID uint) ([]entity.Address, error) {
	var addresses []entity.Address
	err := r.db.Where("user_id = ?", userID).Find(&addresses).Error
	return addresses, err
}

func (r *addressRepository) FindByID(id uint) (*entity.Address, error) {
	var address entity.Address
	err := r.db.First(&address, id).Error
	return &address, err
}

func (r *addressRepository) Update(address *entity.Address) error {
	return r.db.Save(address).Error
}

func (r *addressRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Address{}, id).Error
}
