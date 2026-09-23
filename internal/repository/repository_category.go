package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db}
}

// GetAll returns all category entities in ascending order by name.
// It returns ErrDatabase wrapped with the underlying error if the query fails.
func (r *CategoryRepository) GetAll(ctx context.Context) ([]model.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: query all categories: %w", ErrDatabase, err)
	}
	defer rows.Close()

	categories := make([]model.Category, 0)

	for rows.Next() {
		var category model.Category

		err := rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, fmt.Errorf("%w: scan category row: %w", ErrDatabase, err)
		}

		categories = append(categories, category)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: row iteration: %w", ErrDatabase, err)
	}

	return categories, nil
}

// GetByID retrieves a single category by its id.
// It returns ErrNotFound if no category with the specified ID exists,
// or ErrDatabase wrapped with the underlying error if the query fails.
func (r *CategoryRepository) GetByID(ctx context.Context, id int64) (model.Category, error) {
	query := `SELECT id, name FROM categories WHERE id = ?`
	var category model.Category

	err := r.db.QueryRowContext(ctx, query, id).Scan(&category.ID, &category.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Category{}, fmt.Errorf("%w: category with id %d", ErrNotFound, id)
		}

		return model.Category{}, fmt.Errorf("%w: %w", ErrDatabase, err)
	}

	return category, nil
}
