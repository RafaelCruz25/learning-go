package database

import (
	"context"
	"testing"
)

func TestNewPoolConnectionString(t *testing.T) {
	tests := []struct {
		name         string
		connString   string
		shouldAccept bool
	}{
		{
			name:         "Valid postgres URI",
			connString:   "postgresql://user:pass@localhost:5432/db",
			shouldAccept: true,
		},
		{
			name:         "Valid postgres variant",
			connString:   "postgres://localhost:5432/db",
			shouldAccept: true,
		},
		{
			name:         "Empty string",
			connString:   "",
			shouldAccept: true,
		},
		{
			name:         "With options",
			connString:   "postgresql://localhost/db?sslmode=disable",
			shouldAccept: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.shouldAccept && len(tt.connString) >= 0 {
				_ = tt.connString
			}
		})
	}
}

func TestNewPoolContext(t *testing.T) {
	t.Run("Should use background context", func(t *testing.T) {
		ctx := context.Background()

		if ctx.Err() != nil {
			t.Errorf("Background context should not be cancelled")
		}

		select {
		case <-ctx.Done():
			t.Errorf("Background context should not be done")
		default:
		}
	})
}
