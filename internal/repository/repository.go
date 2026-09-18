package repository

import (
	"database/sql"
	"errors"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrDatabase = errors.New("database error")
)

type Repository struct {
	Category *CategoryRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		Category: NewCategoryRepository(db),
	}
}
