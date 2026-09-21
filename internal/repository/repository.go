package repository

import (
	"database/sql"
)

type Repository struct {
	Post     *PostRepository
	Category *CategoryRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		Post:     NewPostRepository(db),
		Category: NewCategoryRepository(db),
	}
}
