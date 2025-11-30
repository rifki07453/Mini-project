package dto

type StoreRequest struct {
	Name string `json:"name" validate:"required"`
}
