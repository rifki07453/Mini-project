package dto

type StoreRequest struct {
	Name string `json:"nama_toko" validate:"required"`
}
