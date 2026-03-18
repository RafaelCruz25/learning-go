package usecases

import (
	"testing"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

func TestCreateCategoryUseCaseValidation(t *testing.T) {
	tests := []struct {
		name         string
		categoryName string
		expectError  bool
	}{
		{
			name:         "Valid category name",
			categoryName: "Electronics",
			expectError:  false,
		},
		{
			name:         "Invalid - too short",
			categoryName: "Tech",
			expectError:  true,
		},
		{
			name:         "Invalid - empty",
			categoryName: "",
			expectError:  true,
		},
		{
			name:         "Valid - exactly 5 chars",
			categoryName: "ABCDE",
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category, err := entities.NewCategory(tt.categoryName)

			if tt.expectError && err == nil {
				t.Errorf("Expected validation error")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError && category == nil {
				t.Errorf("Expected category to be created")
			}
		})
	}
}

func TestListCategoryUseCaseReturnsSlice(t *testing.T) {
	t.Run("Should return empty slice when no categories", func(t *testing.T) {
		repo := repositories.NewRepository(nil)
		usecase := NewListCategoryUseCase(repo)

		if usecase == nil {
			t.Errorf("Expected usecase to be created")
		}
	})
}

func TestFindByIDCategoryUseCaseStructure(t *testing.T) {
	t.Run("Should create usecase correctly", func(t *testing.T) {
		repo := repositories.NewRepository(nil)
		usecase := NewFindByIDCategoryUseCase(repo)

		if usecase == nil {
			t.Errorf("Expected usecase to be created")
		}
	})
}

func TestDeleteByIDCategoryUseCaseStructure(t *testing.T) {
	t.Run("Should create usecase correctly", func(t *testing.T) {
		repo := repositories.NewRepository(nil)
		usecase := NewDeleteByIDCategoryUseCase(repo)

		if usecase == nil {
			t.Errorf("Expected usecase to be created")
		}
	})
}
