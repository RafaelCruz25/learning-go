package repositories

import (
	"context"
	"errors"

	"github.com/RafaelCruz25/learning-go/internal/entities"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCategoryNotFound = errors.New("Category Not Found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Save(ctx context.Context, category *entities.Category) error {
	_, err := r.db.Exec(
		ctx,
		"INSERT INTO categories (name) VALUES ($1)",
		category.Name,
	)

	return err
}

func (r *Repository) FindAll(ctx context.Context) ([]*entities.Category, error) {
	rows, err := r.db.Query(ctx, "SELECT id, name, created_at, updated_at FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*entities.Category
	for rows.Next() {
		var category entities.Category
		if err := rows.Scan(&category.ID, &category.Name, &category.CreatedAt, &category.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}

	return categories, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*entities.Category, error) {
	row := r.db.QueryRow(ctx, "SELECT id, name, created_at, updated_at FROM categories WHERE id = $1", id)

	var category entities.Category
	if err := row.Scan(&category.ID, &category.Name, &category.CreatedAt, &category.UpdatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	return &category, nil
}

func (r *Repository) DeleteByID(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, "DELETE FROM categories WHERE id = $1", id)
	return err
}
