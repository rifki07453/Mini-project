package dto

type ProductRequest struct {
	CategoryID  uint    `json:"category_id" form:"category_id" validate:"required"`
	Name        string  `json:"name" form:"name" validate:"required"`
	Price       float64 `json:"price" form:"price" validate:"required"`
	Stock       int     `json:"stock" form:"stock" validate:"required"`
	Description string  `json:"description" form:"description"`
}

type ProductFilter struct {
	Name       string  `query:"name"`
	CategoryID uint    `query:"category_id"`
	StoreID    uint    `query:"store_id"`
	MinPrice   float64 `query:"min_price"`
	MaxPrice   float64 `query:"max_price"`
	Limit      int     `query:"limit"`
	Page       int     `query:"page"`
}
