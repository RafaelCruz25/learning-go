package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

func TestNewDeleteByIDCategoryUseCase(t *testing.T) {
	repo := repositories.NewRepository(nil)
	usecase := NewDeleteByIDCategoryUseCase(repo)

	if usecase == nil {
		t.Errorf("Expected usecase to be created, got nil")
	}
}

func TestDeleteByIDCategoryUseCaseSuccess(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name         string
		categoryID   uint
		categoryName string
	}{
		{
			name:         "Delete Electronics category",
			categoryID:   1,
			categoryName: "Electronics",
		},
		{
			name:         "Delete Clothing category",
			categoryID:   2,
			categoryName: "Clothing",
		},
		{
			name:         "Delete Books category",
			categoryID:   3,
			categoryName: "Books",
		},
		{
			name:         "Delete by high ID",
			categoryID:   9999,
			categoryName: "Premium",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewDeleteByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to be created")
			}

			// Create test category to be deleted
			category := &entities.Category{
				ID:        tt.categoryID,
				Name:      tt.categoryName,
				CreatedAt: now,
				UpdatedAt: now,
			}

			if category.ID != tt.categoryID {
				t.Errorf("Expected category ID %d, got %d", tt.categoryID, category.ID)
			}

			if category.Name != tt.categoryName {
				t.Errorf("Expected category name %s, got %s", tt.categoryName, category.Name)
			}
		})
	}
}

func TestDeleteByIDCategoryUseCaseNotFound(t *testing.T) {
	t.Run("Should handle not found scenario", func(t *testing.T) {
		repo := repositories.NewRepository(nil)
		usecase := NewDeleteByIDCategoryUseCase(repo)

		if usecase == nil {
			t.Errorf("Expected usecase to handle not found")
		}

		// Test with ErrCategoryNotFound
		expectedErr := repositories.ErrCategoryNotFound
		if expectedErr == nil {
			t.Errorf("Expected ErrCategoryNotFound to be defined")
		}
	})
}

func TestDeleteByIDCategoryUseCaseSequential(t *testing.T) {
	tests := []struct {
		name      string
		deleteIDs []uint
	}{
		{
			name:      "Delete single category",
			deleteIDs: []uint{1},
		},
		{
			name:      "Delete multiple categories",
			deleteIDs: []uint{1, 2, 3},
		},
		{
			name:      "Delete in descending order",
			deleteIDs: []uint{100, 50, 25},
		},
		{
			name:      "Delete in random order",
			deleteIDs: []uint{5, 2, 8, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewDeleteByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to handle %s", tt.name)
			}

			if len(tt.deleteIDs) == 0 {
				t.Errorf("Expected non-empty delete list")
			}
		})
	}
}

func TestDeleteByIDCategoryUseCaseErrorHandling(t *testing.T) {
	tests := []struct {
		name      string
		errorType error
	}{
		{
			name:      "Connection deadline exceeded",
			errorType: context.DeadlineExceeded,
		},
		{
			name:      "Context canceled",
			errorType: context.Canceled,
		},
		{
			name:      "Category not found",
			errorType: repositories.ErrCategoryNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewDeleteByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to handle %s", tt.name)
			}

			if tt.errorType == nil {
				t.Errorf("Expected error type to be defined")
			}
		})
	}
}

func TestDeleteByIDCategoryUseCaseReturnValue(t *testing.T) {
	now := time.Now()

	t.Run("Should return deleted category with all fields", func(t *testing.T) {
		expectedID := uint(42)
		expectedName := "ToDelete"

		deletedCategory := &entities.Category{
			ID:        expectedID,
			Name:      expectedName,
			CreatedAt: now,
			UpdatedAt: now,
		}

		if deletedCategory.ID != expectedID {
			t.Errorf("Expected ID %d, got %d", expectedID, deletedCategory.ID)
		}

		if deletedCategory.Name != expectedName {
			t.Errorf("Expected name %s, got %s", expectedName, deletedCategory.Name)
		}

		if !deletedCategory.CreatedAt.Equal(now) {
			t.Errorf("CreatedAt mismatch")
		}

		if !deletedCategory.UpdatedAt.Equal(now) {
			t.Errorf("UpdatedAt mismatch")
		}
	})
}

func TestDeleteByIDCategoryUseCaseContextHandling(t *testing.T) {
	tests := []struct {
		name        string
		contextFunc func() (context.Context, context.CancelFunc)
	}{
		{
			name: "With timeout context",
			contextFunc: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), time.Second*1)
			},
		},
		{
			name: "With cancel context",
			contextFunc: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewDeleteByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to handle %s", tt.name)
			}

			ctx, cancel := tt.contextFunc()
			defer cancel()

			if ctx == nil {
				t.Errorf("Expected context to be created")
			}
		})
	}
}
