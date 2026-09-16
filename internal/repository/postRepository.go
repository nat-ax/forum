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

func(r *PostRepository) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // use transactions 
	if err != nil {
		return model.Post{}, err // TODO: implement proper error handling
	}

	defer tx.Rollback()

	var post model.Post

	row := tx.QueryRowContext(
	ctx,
	`INSERT INTO posts (title, sub_title, text)
	VALUES (?, ?, ?)
	RETURNING id, title, sub_title, text, likes, created_at
	`,
	req.Title,
	req.SubTitle,
	req.Text,
	) 
	if err != nil {
		return model.Post{}, err // TODO: implement proper error handling
	}

	err = row.Scan(
	&post.ID, 
	&post.Title, 
	&post.SubTitle, 
	&post.Text, 
	&post.Likes, 
	&post.CreatedAt, 
	)
	
	// TODO: Create a link between the user and the post 

	if err := tx.Commit(); err != nil {
		return model.Post{}, err // TODO: implement proper error handling
	}

	return post, nil
}

func(r *PostRepository) GetPostByID(ctx context.Context, id int) {

}

func(r *PostRepository) GetAllPosts(ctx context.Context) {

}

func(r *PostRepository) PatchPost(ctx context.Context) {

}

func(r *PostRepository) DeletePost(ctx context.Context) {

}
