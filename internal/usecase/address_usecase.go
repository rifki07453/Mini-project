package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
	"errors"
)

type AddressUsecase interface {
	Create(userID uint, req dto.AddressRequest) error
	FindAll(userID uint) ([]entity.Address, error)
	FindByID(userID, addressID uint) (*entity.Address, error)
	Update(userID, addressID uint, req dto.AddressRequest) error
	Delete(userID, addressID uint) error
}

type addressUsecase struct {
	addressRepo repository.AddressRepository
}

func NewAddressUsecase(addressRepo repository.AddressRepository) AddressUsecase {
	return &addressUsecase{addressRepo}
}

func (u *addressUsecase) Create(userID uint, req dto.AddressRequest) error {
	address := &entity.Address{
		UserID:     userID,
		Title:      req.Title,
		Recipient:  req.Recipient,
		Phone:      req.Phone,
		Detail:     req.Detail,
		City:       req.City,
		Province:   req.Province,
		PostalCode: req.PostalCode,
	}
	return u.addressRepo.Create(address)
}

func (u *addressUsecase) FindAll(userID uint) ([]entity.Address, error) {
	return u.addressRepo.FindAllByUserID(userID)
}

func (u *addressUsecase) FindByID(userID, addressID uint) (*entity.Address, error) {
	address, err := u.addressRepo.FindByID(addressID)
	if err != nil {
		return nil, err
	}
	if address.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	return address, nil
}

func (u *addressUsecase) Update(userID, addressID uint, req dto.AddressRequest) error {
	address, err := u.addressRepo.FindByID(addressID)
	if err != nil {
		return err
	}
	if address.UserID != userID {
		return errors.New("unauthorized")
	}

	address.Title = req.Title
	address.Recipient = req.Recipient
	address.Phone = req.Phone
	address.Detail = req.Detail
	address.City = req.City
	address.Province = req.Province
	address.PostalCode = req.PostalCode

	return u.addressRepo.Update(address)
}

func (u *addressUsecase) Delete(userID, addressID uint) error {
	address, err := u.addressRepo.FindByID(addressID)
	if err != nil {
		return err
	}
	if address.UserID != userID {
		return errors.New("unauthorized")
	}
	return u.addressRepo.Delete(addressID)
}
