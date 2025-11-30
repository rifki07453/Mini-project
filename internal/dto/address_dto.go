package dto

type AddressRequest struct {
	Title      string `json:"judul_alamat" validate:"required"`
	Recipient  string `json:"nama_penerima" validate:"required"`
	Phone      string `json:"no_telp" validate:"required"`
	Detail     string `json:"detail_alamat" validate:"required"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
}
