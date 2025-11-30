package dto

type RegisterRequest struct {
	Name         string `json:"nama" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
	Phone        string `json:"no_telp" validate:"required"`
	Password     string `json:"kata_sandi" validate:"required,min=6"`
	TanggalLahir string `json:"tanggal_lahir"`
	JenisKelamin string `json:"jenis_kelamin"`
	Tentang      string `json:"tentang"`
	Pekerjaan    string `json:"pekerjaan"`
	IdProvinsi   string `json:"id_provinsi"`
	IdKota       string `json:"id_kota"`
}

type LoginRequest struct {
	Phone    string `json:"no_telp" validate:"required"`
	Password string `json:"kata_sandi" validate:"required"`
}

type UserResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"nama"`
	Email        string `json:"email"`
	Phone        string `json:"no_telp"`
	TanggalLahir string `json:"tanggal_lahir"`
	Pekerjaan    string `json:"pekerjaan"`
	IdProvinsi   string `json:"id_provinsi"`
	IdKota       string `json:"id_kota"`
}
