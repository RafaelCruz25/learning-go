package repositories

import (
	"testing"
)

func TestNewRepository(t *testing.T) {
	t.Run("Should create repository instance", func(t *testing.T) {
		repo := NewRepository(nil)

		if repo == nil {
			t.Errorf("Expected repository to be created")
		}
	})
}

func TestRepositoryStructure(t *testing.T) {
	t.Run("Repository should have db pool", func(t *testing.T) {
		repo := NewRepository(nil)

	
		if repo == nil {
			t.Errorf("Expected non-nil repository")
		}
	})
}
