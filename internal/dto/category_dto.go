package dto

type CategoryRequest struct {
	Name string `json:"nama_category" validate:"required"`
}
