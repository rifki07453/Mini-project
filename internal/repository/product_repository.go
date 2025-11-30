package repository

import (
	"Rakamin_Mini_Project/internal/entity"

	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *entity.Product) error
	FindAll(filter map[string]interface{}, pagination map[string]int) ([]entity.Product, int64, error)
	FindByID(id uint) (*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindAll(filter map[string]interface{}, pagination map[string]int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	query := r.db.Model(&entity.Product{})

	if val, ok := filter["name"]; ok && val != "" {
		query = query.Where("name LIKE ?", "%"+val.(string)+"%")
	}
	if val, ok := filter["category_id"]; ok && val != 0 {
		query = query.Where("category_id = ?", val)
	}
	if val, ok := filter["store_id"]; ok && val != 0 {
		query = query.Where("store_id = ?", val)
	}
	if val, ok := filter["min_price"]; ok && val != 0 {
		query = query.Where("reseller_price >= ?", val)
	}
	if val, ok := filter["max_price"]; ok && val != 0 {
		query = query.Where("reseller_price <= ?", val)
	}

	query.Count(&total)

	limit := pagination["limit"]
	offset := pagination["offset"]

	err := query.Limit(limit).Offset(offset).Preload("Category").Find(&products).Error
	return products, total, err
}

func (r *productRepository) FindByID(id uint) (*entity.Product, error) {
	var product entity.Product
	err := r.db.Preload("Category").First(&product, id).Error
	return &product, err
}

func (r *productRepository) Update(product *entity.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Product{}, id).Error
}
