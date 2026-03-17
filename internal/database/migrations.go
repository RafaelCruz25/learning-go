package database

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RunMigrations(pool *pgxpool.Pool) error {
	// Procurar a pasta migrations testando caminhos comuns
	var migrationsDir string
	paths := []string{
		"migrations",
		"../migrations",
		"../../migrations",
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			migrationsDir = p
			break
		}
	}

	if migrationsDir == "" {
		log.Println("Migrations directory not found, skipping migrations")
		return nil
	}

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		log.Printf("Error reading migrations directory: %v", err)
		return nil
	}

	// Filter and sort SQL files
	var sqlFiles []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".sql" {
			sqlFiles = append(sqlFiles, file.Name())
		}
	}
	sort.Strings(sqlFiles)

	// Execute each migration
	for _, file := range sqlFiles {
		filePath := filepath.Join(migrationsDir, file)
		content, err := os.ReadFile(filePath)
		if err != nil {
			log.Printf("Error reading migration file %s: %v", file, err)
			return err
		}

		log.Printf("Running migration: %s", file)
		_, err = pool.Exec(context.Background(), string(content))
		if err != nil {
			log.Printf("Error executing migration %s: %v", file, err)
			return err
		}
	}

	log.Println("All migrations completed successfully")
	return nil
}
