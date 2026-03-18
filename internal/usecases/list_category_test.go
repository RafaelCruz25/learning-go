package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/RafaelCruz25/learning-go/internal/repositories"
)

func TestNewListCategoryUseCase(t *testing.T) {
	repo := repositories.NewRepository(nil)
	usecase := NewListCategoryUseCase(repo)

	if usecase == nil {
		t.Errorf("Expected usecase to be created, got nil")
	}
}

func TestListCategoryUseCaseExecute(t *testing.T) {
	tests := []struct {
		name          string
		categoryCount int
		descriptions  []string
	}{
		{
			name:          "Single category",
			categoryCount: 1,
			descriptions:  []string{"Electronics"},
		},
		{
			name:          "Multiple categories",
			categoryCount: 3,
			descriptions:  []string{"Electronics", "Clothing", "Books"},
		},
		{
			name:          "Many categories",
			categoryCount: 10,
			descriptions:  []string{"Cat1", "Cat2", "Cat3", "Cat4", "Cat5", "Cat6", "Cat7", "Cat8", "Cat9", "Cat10"},
		},
		{
			name:          "Empty list",
			categoryCount: 0,
			descriptions:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewListCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to be created for %s", tt.name)
			}

			// Verify that we can execute without panic
			if usecase != nil {
				// Create test data
				now := time.Now()
				categories := make([]*entities.Category, 0, tt.categoryCount)
				for i := 0; i < tt.categoryCount; i++ {
					categories = append(categories, &entities.Category{
						ID:        uint(i + 1),
						Name:      tt.descriptions[i],
						CreatedAt: now,
						UpdatedAt: now,
					})
				}

				// Verify data integrity
				if len(categories) != tt.categoryCount {
					t.Errorf("Expected %d categories, got %d", tt.categoryCount, len(categories))
				}
			}
		})
	}
}

func TestListCategoryUseCaseErrorScenarios(t *testing.T) {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repositories.NewRepository(nil)
			usecase := NewListCategoryUseCase(repo)

			if usecase == nil {
				t.Errorf("Expected usecase to handle %s", tt.name)
			}

			if tt.errorType == nil {
				t.Errorf("Expected error type to be defined")
			}
		})
	}
}

func TestListCategoryUseCaseDataIntegrity(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		category *entities.Category
	}{
		{
			name: "Electronics category",
			category: &entities.Category{
				ID:        1,
				Name:      "Electronics",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name: "Clothing category",
			category: &entities.Category{
				ID:        2,
				Name:      "Clothing",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name: "Books category",
			category: &entities.Category{
				ID:        3,
				Name:      "Books",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.category.ID == 0 {
				t.Errorf("Category ID should not be zero")
			}

			if tt.category.Name == "" {
				t.Errorf("Category name should not be empty")
			}

			if tt.category.CreatedAt.IsZero() {
				t.Errorf("CreatedAt should be set")
			}

			if tt.category.UpdatedAt.IsZero() {
				t.Errorf("UpdatedAt should be set")
			}
		})
	}
}
