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
	Update(userID uint, req dto.StoreRequest) error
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

func (u *storeUsecase) Update(userID uint, req dto.StoreRequest) error {
	store, err := u.storeRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	if store.UserID != userID {
		return errors.New("unauthorized")
	}

	store.Name = req.Name
	store.Url = utils.GenerateSlug(req.Name)
	return u.storeRepo.Update(store)
}
