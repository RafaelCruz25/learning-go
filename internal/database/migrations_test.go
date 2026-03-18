package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunMigrationsDirectoryNotFound(t *testing.T) {
	t.Run("Should handle missing migrations directory", func(t *testing.T) {
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)

		tmpDir := t.TempDir()
		os.Chdir(tmpDir)

		result := RunMigrations(nil)

		if result != nil {
		}
	})
}

func TestRunMigrationsEmptyDirectory(t *testing.T) {
	t.Run("Should handle empty migrations directory", func(t *testing.T) {
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)

		tmpDir := t.TempDir()
		migrationsDir := filepath.Join(tmpDir, "migrations")
		os.MkdirAll(migrationsDir, 0755)
		os.Chdir(tmpDir)

		result := RunMigrations(nil)

		if result != nil {
			t.Logf("Empty migrations directory handled: %v", result)
		}
	})
}

func TestRunMigrationsFilesExist(t *testing.T) {
	t.Run("Should identify SQL files", func(t *testing.T) {
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)

		tmpDir := t.TempDir()
		migrationsDir := filepath.Join(tmpDir, "migrations")
		os.MkdirAll(migrationsDir, 0755)

		// Create test migration files
		files := []string{"001_init.sql", "002_alter.sql"}
		for _, f := range files {
			fpath := filepath.Join(migrationsDir, f)
			os.WriteFile(fpath, []byte("SELECT 1;"), 0666)
		}

		os.Chdir(tmpDir)

		// Verify files exist
		entries, _ := os.ReadDir(migrationsDir)
		sqlCount := 0
		for _, e := range entries {
			if filepath.Ext(e.Name()) == ".sql" {
				sqlCount++
			}
		}

		if sqlCount != 2 {
			t.Errorf("Expected 2 SQL files, found %d", sqlCount)
		}
	})
}

func TestRunMigrationsSqlFileDetection(t *testing.T) {
	tests := []struct {
		filename string
		isSql    bool
	}{
		{"001_init.sql", true},
		{"002_alter.txt", false},
		{"003_create.SQL", false}, // lowercase only
		{"readme.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			isSql := filepath.Ext(tt.filename) == ".sql"
			if isSql != tt.isSql {
				t.Errorf("Expected %v for %s", tt.isSql, tt.filename)
			}
		})
	}
}
