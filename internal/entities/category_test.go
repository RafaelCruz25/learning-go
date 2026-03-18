package entities

import (
	"testing"
	"time"
)

func TestNewCategory(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedError bool
		errorContains string
	}{
		{
			name:          "Valid category name",
			input:         "Electronics",
			expectedError: false,
		},
		{
			name:          "Valid long category name",
			input:         "Books and Magazines",
			expectedError: false,
		},
		{
			name:          "Name too short - 4 chars",
			input:         "Tech",
			expectedError: true,
			errorContains: "Name must be",
		},
		{
			name:          "Name too short - 3 chars",
			input:         "App",
			expectedError: true,
			errorContains: "Name must be",
		},
		{
			name:          "Empty name",
			input:         "",
			expectedError: true,
			errorContains: "Name must be",
		},
		{
			name:          "Exactly 5 chars - valid",
			input:         "ABCDE",
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category, err := NewCategory(tt.input)

			if tt.expectedError && err == nil {
				t.Errorf("Expected error but got nil")
			}

			if !tt.expectedError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectedError {
				if category == nil {
					t.Errorf("Expected category to not be nil")
				}
				if category.Name != tt.input {
					t.Errorf("Expected name %s, got %s", tt.input, category.Name)
				}
				if category.ID != 0 {
					t.Errorf("Expected ID to be 0 for new category, got %d", category.ID)
				}
				if category.CreatedAt.IsZero() {
					t.Errorf("Expected CreatedAt to be set")
				}
				if category.UpdatedAt.IsZero() {
					t.Errorf("Expected UpdatedAt to be set")
				}
			}
		})
	}
}

func TestCategoryIsValid(t *testing.T) {
	tests := []struct {
		name          string
		category      *Category
		expectedError bool
	}{
		{
			name: "Valid category",
			category: &Category{
				ID:        1,
				Name:      "Valid Name",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectedError: false,
		},
		{
			name: "Invalid category - name too short",
			category: &Category{
				Name: "Test",
			},
			expectedError: true,
		},
		{
			name: "Invalid category - empty name",
			category: &Category{
				Name: "",
			},
			expectedError: true,
		},
		{
			name: "Invalid category - single char",
			category: &Category{
				Name: "A",
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.category.IsValid()

			if tt.expectedError && err == nil {
				t.Errorf("Expected error but got nil")
			}

			if !tt.expectedError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}
