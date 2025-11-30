package dto

type TransactionDetailRequest struct {
	ProductID uint `json:"product_id" validate:"required"`
	Quantity  int  `json:"kuantitas" validate:"required,min=1"`
}

type TransactionRequest struct {
	AddressID     uint                       `json:"alamat_kirim" validate:"required"`
	PaymentMethod string                     `json:"method_bayar" validate:"required"`
	Details       []TransactionDetailRequest `json:"detail_trx" validate:"required,min=1"`
}
