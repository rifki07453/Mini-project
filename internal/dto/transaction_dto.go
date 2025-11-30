package dto

type TransactionDetailRequest struct {
	ProductID uint `json:"product_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"required,min=1"`
}

type TransactionRequest struct {
	AddressID     uint                       `json:"address_id" validate:"required"`
	PaymentMethod string                     `json:"payment_method" validate:"required"`
	Details       []TransactionDetailRequest `json:"details" validate:"required,min=1"`
}
