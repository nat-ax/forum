package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
)

// GetUserByID fetches a user by unique identifier.
func (r *Repository) GetUserByID(id int64) (*model.User, error) {
	query := `SELECT id, email, username, created_at FROM users WHERE id = ?`
	var user model.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("%w: query user by id: %w", ErrDatabase, err)
	}

	return &user, nil
}
