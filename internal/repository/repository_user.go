package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
	"strings"

	"github.com/mattn/go-sqlite3"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db}
}

// CreateUser inserts a new user and returns user's ID.
// It returns ErrEmailConflict if the email is taken,
// ErrUsernameConflict if the username is taken,
// ErrConflict for general conflicts, or ErrDatabase if the query fails.
func (r *UserRepository) Create(ctx context.Context, email, username string) (int64, error) {
	query := `INSERT INTO users (email, username) VALUES (?, ?)`

	res, err := r.db.ExecContext(ctx, query, email, username)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && errors.Is(sqliteErr.ExtendedCode, sqlite3.ErrConstraintUnique) {
			msg := err.Error()
			switch {
			case strings.Contains(msg, "users.email"):
				return 0, fmt.Errorf("%w: %s", ErrEmailConflict, email)
			case strings.Contains(msg, "users.username"):
				return 0, fmt.Errorf("%w: %s", ErrUsernameConflict, username)
			default:
				return 0, fmt.Errorf("%w: %w", ErrConflict, err)
			}
		}
		return 0, fmt.Errorf("%w: insert user: %w", ErrDatabase, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%w: last insert id: %w", ErrDatabase, err)
	}

	return id, nil
}

// GetUserByID fetches a user by unique identifier.
// It returns ErrNotFound if there is no user with given ID,
// or ErrDatabase if the query fails.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (model.User, error) {
	query := `SELECT id, email, username, created_at FROM users WHERE id = ?`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, fmt.Errorf("%w: user id %d", ErrNotFound, id)
		}
		return model.User{}, fmt.Errorf("%w: query user by id: %w", ErrDatabase, err)
	}

	return user, nil
}

// GetUserByEmail fetches a user by their unique email address.
// It returns ErrNotFound if there is no user with the given email,
// or ErrDatabase if the query fails.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	query := `SELECT id, email, username, created_at FROM users WHERE email = ?`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, fmt.Errorf("%w: email %s", ErrNotFound, email)
		}
		return model.User{}, fmt.Errorf("%w: query user by email %s: %w", ErrDatabase, email, err)
	}

	return user, nil
}

// GetUserByUsername fetches a user by their unique username.
// It returns ErrNotFound if there is no user with the given username,
// or ErrDatabase if the query fails.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (model.User, error) {
	query := `SELECT id, email, username, created_at FROM users WHERE username = ?`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, fmt.Errorf("%w: username %s", ErrNotFound, username)
		}
		return model.User{}, fmt.Errorf("%w: query user by username %s: %w", ErrDatabase, username, err)
	}

	return user, nil
}

// Delete removes a user by their ID.
// It returns ErrNotFound if no user with the specified ID exists,
// or ErrDatabase if the query fails.
func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("%w: delete user id %d: %w", ErrDatabase, id, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: rows affected: %w", ErrDatabase, err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: user id %d", ErrNotFound, id)
	}

	return nil
}
