package usecases

import (
	"context"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

type findByIDCategoryUseCase struct {
	repository *repositories.Repository
}

func NewFindByIDCategoryUseCase(repository *repositories.Repository) *findByIDCategoryUseCase {
	return &findByIDCategoryUseCase{repository}
}

func (u *findByIDCategoryUseCase) Execute(ctx context.Context, id string) (*entities.Category, error) {
	category, err := u.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return category, nil
}
