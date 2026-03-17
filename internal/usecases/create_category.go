package usecases

import (
	"context"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

type createCategoryUseCase struct {
	repository *repositories.Repository
}

func NewCreateCategoryUseCase(repository *repositories.Repository) *createCategoryUseCase {
	return &createCategoryUseCase{repository}
}

func (u *createCategoryUseCase) Execute(ctx context.Context, name string) error {
	category, err := entities.NewCategory(name)

	if err != nil {
		return err
	}

	err = u.repository.Save(ctx, category)

	if err != nil {
		return err
	}

	return nil
}
