package repository

import (
	"Rakamin_Mini_Project/internal/entity"

	"gorm.io/gorm"
)

type StoreRepository interface {
	FindByUserID(userID uint) (*entity.Store, error)
	Update(store *entity.Store) error
	FindAll() ([]entity.Store, error)
	FindByID(id uint) (*entity.Store, error)
}

type storeRepository struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) StoreRepository {
	return &storeRepository{db}
}

func (r *storeRepository) FindByUserID(userID uint) (*entity.Store, error) {
	var store entity.Store
	err := r.db.Where("user_id = ?", userID).First(&store).Error
	return &store, err
}

func (r *storeRepository) Update(store *entity.Store) error {
	return r.db.Save(store).Error
}

func (r *storeRepository) FindAll() ([]entity.Store, error) {
	var stores []entity.Store
	err := r.db.Find(&stores).Error
	return stores, err
}

func (r *storeRepository) FindByID(id uint) (*entity.Store, error) {
	var store entity.Store
	err := r.db.First(&store, id).Error
	return &store, err
}
