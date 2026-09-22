package repository

import (
	"database/sql"
)

type Repository struct {
	User     *UserRepository
	Post     *PostRepository
	Category *CategoryRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		User:     NewUserRepository(db),
		Post:     NewPostRepository(db),
		Category: NewCategoryRepository(db),
	}
}
