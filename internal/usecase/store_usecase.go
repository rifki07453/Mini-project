package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
	"Rakamin_Mini_Project/pkg/utils"
	"errors"
)

type StoreUsecase interface {
	GetMyStore(userID uint) (*entity.Store, error)
	Update(userID uint, req dto.StoreRequest, imagePath string) error
	FindAll() ([]entity.Store, error)
	FindByID(id uint) (*entity.Store, error)
}

type storeUsecase struct {
	storeRepo repository.StoreRepository
}

func NewStoreUsecase(storeRepo repository.StoreRepository) StoreUsecase {
	return &storeUsecase{storeRepo}
}

func (u *storeUsecase) GetMyStore(userID uint) (*entity.Store, error) {
	return u.storeRepo.FindByUserID(userID)
}

func (u *storeUsecase) Update(userID uint, req dto.StoreRequest, imagePath string) error {
	store, err := u.storeRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	if store.UserID != userID {
		return errors.New("unauthorized")
	}

	store.Name = req.Name
	store.Url = utils.GenerateSlug(req.Name)
	if imagePath != "" {
		store.UrlFoto = imagePath
	}
	return u.storeRepo.Update(store)
}

func (u *storeUsecase) FindAll() ([]entity.Store, error) {
	return u.storeRepo.FindAll()
}

func (u *storeUsecase) FindByID(id uint) (*entity.Store, error) {
	return u.storeRepo.FindByID(id)
}
