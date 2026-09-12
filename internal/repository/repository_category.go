package repository

import (
	"fmt"
	"forum/internal/model"
)

// GetAllCategories returns all category entities in ascending order by name.
func (r *Repository) GetAllCategories() ([]model.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name ASC`

	rows, err := r.db.Query(query)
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
