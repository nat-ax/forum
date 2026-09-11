package repository 

import (
	"fmt" 
	"context" 
	"database/sql"


	"forum/internal/model"
)

type PostRepository struct {
	db *sql.db
}

func NewPostRepository(db *sql.db) *PostRepository {
	return &PostRepository{
	db: db,
	}
}

func(r *PostRepository) GetPostByID(ctx context.Context, id int) {

}

func(r *PostRepository) GetAllPosts(ctx context.Context) {

}

func(r *PostRepository) CreatePost(ctx context.Context) {

}

func(r *PostRepository) PatchPost(ctx context.Context) {

}

func(r *PostRepository) DeletePost(ctx context.Context) {

}
