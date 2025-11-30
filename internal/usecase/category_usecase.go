package usecase

import (
	"Rakamin_Mini_Project/internal/dto"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/repository"
)

type CategoryUsecase interface {
	Create(req dto.CategoryRequest) error
	FindAll() ([]entity.Category, error)
	FindByID(id uint) (*entity.Category, error)
	Update(id uint, req dto.CategoryRequest) error
	Delete(id uint) error
}

type categoryUsecase struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryUsecase(categoryRepo repository.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{categoryRepo}
}

func (u *categoryUsecase) Create(req dto.CategoryRequest) error {
	category := &entity.Category{
		Name: req.Name,
	}
	return u.categoryRepo.Create(category)
}

func (u *categoryUsecase) FindAll() ([]entity.Category, error) {
	return u.categoryRepo.FindAll()
}

func (u *categoryUsecase) FindByID(id uint) (*entity.Category, error) {
	return u.categoryRepo.FindByID(id)
}

func (u *categoryUsecase) Update(id uint, req dto.CategoryRequest) error {
	category, err := u.categoryRepo.FindByID(id)
	if err != nil {
		return err
	}
	category.Name = req.Name
	return u.categoryRepo.Update(category)
}

func (u *categoryUsecase) Delete(id uint) error {
	return u.categoryRepo.Delete(id)
}
