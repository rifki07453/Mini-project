package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
	"Rakamin_Mini_Project/pkg/utils"
	"errors"
)

type UserUsecase interface {
	Register(req dto.RegisterRequest) error
	Login(req dto.LoginRequest) (string, error)
	UpdateProfile(userID uint, req dto.RegisterRequest) error
	GetProfile(userID uint) (*entity.User, error)
}

type userUsecase struct {
	userRepo repository.UserRepository
}

func NewUserUsecase(userRepo repository.UserRepository) UserUsecase {
	return &userUsecase{userRepo}
}

func (u *userUsecase) Register(req dto.RegisterRequest) error {
	// Check if email already exists
	existingUser, _ := u.userRepo.FindByEmail(req.Email)
	if existingUser != nil && existingUser.ID != 0 {
		return errors.New("email already registered")
	}

	// Check if phone already exists
	existingPhone, _ := u.userRepo.FindByPhone(req.Phone)
	if existingPhone != nil && existingPhone.ID != 0 {
		return errors.New("phone number already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// Create User with Store
	user := &entity.User{
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		Password:     hashedPassword,
		TanggalLahir: req.TanggalLahir,
		JenisKelamin: req.JenisKelamin,
		Tentang:      req.Tentang,
		Pekerjaan:    req.Pekerjaan,
		IdProvinsi:   req.IdProvinsi,
		IdKota:       req.IdKota,
		Store: &entity.Store{
			Name: "Toko " + req.Name,
			Url:  utils.GenerateSlug("Toko " + req.Name),
		},
	}

	return u.userRepo.Create(user)
}

func (u *userUsecase) Login(req dto.LoginRequest) (string, error) {
	// Login by Phone (no_telp) as per Postman
	user, err := u.userRepo.FindByPhone(req.Phone)
	if err != nil || user.ID == 0 {
		return "", errors.New("invalid phone or password")
	}

	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return "", errors.New("invalid phone or password")
	}

	token, err := utils.GenerateToken(user.ID, user.IsAdmin)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (u *userUsecase) UpdateProfile(userID uint, req dto.RegisterRequest) error {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		// Check if email is taken by another user
		existingUser, _ := u.userRepo.FindByEmail(req.Email)
		if existingUser.ID != 0 && existingUser.ID != user.ID {
			return errors.New("email already registered")
		}
		user.Email = req.Email
	}
	if req.Phone != "" {
		// Check if phone is taken
		existingPhone, _ := u.userRepo.FindByPhone(req.Phone)
		if existingPhone.ID != 0 && existingPhone.ID != user.ID {
			return errors.New("phone number already registered")
		}
		user.Phone = req.Phone
	}
	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return err
		}
		user.Password = hashedPassword
	}

	return u.userRepo.Update(user)
}

func (u *userUsecase) GetProfile(userID uint) (*entity.User, error) {
	return u.userRepo.FindByID(userID)
}
