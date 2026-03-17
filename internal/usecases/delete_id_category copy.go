package usecases

import (
	"context"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

type deleteByIDCategoryUseCase struct {
	repository *repositories.Repository
}

func NewDeleteByIDCategoryUseCase(repository *repositories.Repository) *deleteByIDCategoryUseCase {
	return &deleteByIDCategoryUseCase{repository}
}

func (u *deleteByIDCategoryUseCase) Execute(ctx context.Context, id string) (*entities.Category, error) {
	category, err := u.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := u.repository.DeleteByID(ctx, id); err != nil {
		return nil, err
	}
	return category, nil
}
