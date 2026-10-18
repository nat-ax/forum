package repository

import (
	"database/sql"
)

type Repository struct {
	User     *UserRepository
	Post     *PostRepository
	Category *CategoryRepository
	Comment  *CommentRepository
	Vote     *VoteRepository
	Favorite *FavoriteRepository
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		User:     NewUserRepository(db),
		Post:     NewPostRepository(db),
		Category: NewCategoryRepository(db),
		Comment:  NewCommentRepository(db),
		Vote:     NewVoteRepository(db),
		Favorite: NewFavoriteRepository(db),
	}
}
