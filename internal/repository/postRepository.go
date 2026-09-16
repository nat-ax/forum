package repository 

import (
	"context" 
	"database/sql"


	"forum/internal/model"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{
	db: db,
	}
}

func(r *PostRepository) GetPostByID(ctx context.Context, id int) {

}

func(r *PostRepository) GetAllPosts(ctx context.Context) {

}

func(r *PostRepository) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	var post model.Post

	return post, nil
}

func(r *PostRepository) PatchPost(ctx context.Context) {

}

func(r *PostRepository) DeletePost(ctx context.Context) {

}
