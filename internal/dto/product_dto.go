package dto

type ProductRequest struct {
	CategoryID    uint    `json:"category_id" form:"category_id" validate:"required"`
	Name          string  `json:"nama_produk" form:"nama_produk" validate:"required"`
	ResellerPrice float64 `json:"harga_reseller" form:"harga_reseller" validate:"required"`
	ConsumerPrice float64 `json:"harga_konsumen" form:"harga_konsumen" validate:"required"`
	Stock         int     `json:"stok" form:"stok" validate:"required"`
	Description   string  `json:"deskripsi" form:"deskripsi"`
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
