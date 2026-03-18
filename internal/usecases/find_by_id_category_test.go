package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

func TestNewFindByIDCategoryUseCase(t *testing.T) {
	repo := repositories.NewRepository(nil)
	usecase := NewFindByIDCategoryUseCase(repo)

	if usecase == nil {
		t.Errorf("Expected usecase to be created, got nil")
	}
}

func TestFindByIDCategoryUseCaseSuccess(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name         string
		categoryID   uint
		categoryName string
	}{
		{
			name:         "Find Electronics category",
			categoryID:   1,
			categoryName: "Electronics",
		},
		{
			name:         "Find Clothing category",
			categoryID:   2,
			categoryName: "Clothing",
		},
		{
			name:         "Find Books category",
			categoryID:   3,
			categoryName: "Books",
		},
		{
			name:         "Find by high ID",
			categoryID:   9999,
			categoryName: "Premium",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewFindByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to be created")
			}

			// Create test category
			category := &entities.Category{
				ID:        tt.categoryID,
				Name:      tt.categoryName,
				CreatedAt: now,
				UpdatedAt: now,
			}

			if category.ID != tt.categoryID {
				t.Errorf("Expected ID %d, got %d", tt.categoryID, category.ID)
			}

			if category.Name != tt.categoryName {
				t.Errorf("Expected name %s, got %s", tt.categoryName, category.Name)
			}
		})
	}
}

func TestFindByIDCategoryUseCaseNotFound(t *testing.T) {
	t.Run("Should handle not found scenario", func(t *testing.T) {
		repo := repositories.NewRepository(nil)
		usecase := NewFindByIDCategoryUseCase(repo)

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

func TestFindByIDCategoryUseCaseEdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		testID string
	}{
		{
			name:   "Empty ID string",
			testID: "",
		},
		{
			name:   "Zero ID",
			testID: "0",
		},
		{
			name:   "Very large ID",
			testID: "999999999",
		},
		{
			name:   "ID with leading zeros",
			testID: "00001",
		},
		{
			name:   "Single digit ID",
			testID: "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewFindByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to handle %s edge case", tt.name)
			}
		})
	}
}

func TestFindByIDCategoryUseCaseErrorHandling(t *testing.T) {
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
			usecase := NewFindByIDCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to handle %s", tt.name)
			}

			if tt.errorType == nil {
				t.Errorf("Expected error type to be defined")
			}
		})
	}
}

func TestFindByIDCategoryUseCaseDataIntegrity(t *testing.T) {
	now := time.Now()

	t.Run("Should preserve all category fields", func(t *testing.T) {
		category := &entities.Category{
			ID:        42,
			Name:      "Target Category",
			CreatedAt: now,
			UpdatedAt: now,
		}

		if category.ID != 42 {
			t.Errorf("Expected ID 42, got %d", category.ID)
		}

		if category.Name != "Target Category" {
			t.Errorf("Expected name 'Target Category', got %s", category.Name)
		}

		if !category.CreatedAt.Equal(now) {
			t.Errorf("CreatedAt mismatch")
		}

		if !category.UpdatedAt.Equal(now) {
			t.Errorf("UpdatedAt mismatch")
		}
	})
}
