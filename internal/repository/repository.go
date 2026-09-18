package repository

import (
	"database/sql"
)

type Repository struct {
	Category *CategoryRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		Category: NewCategoryRepository(db),
	}
}
