package usecases

import (
	"context"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

type listCategoryUseCase struct {
	repository *repositories.Repository
}

func NewListCategoryUseCase(repository *repositories.Repository) *listCategoryUseCase {
	return &listCategoryUseCase{repository}
}

func (u *listCategoryUseCase) Execute(ctx context.Context) ([]*entities.Category, error) {
	categories, err := u.repository.FindAll(ctx)

	if err != nil {
		return nil, err
	}

	return categories, nil
}
