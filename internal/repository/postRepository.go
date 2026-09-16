package repository 

import (
	"context" 
	"database/sql"
	"errors"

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

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return model.Post{}, err // TODO: implement proper error handling
	}

	defer tx.Rollback()

	var post model.Post

	// TODO: Create a link between the user and the post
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
	

	if err := tx.Commit(); err != nil {
		return model.Post{}, err // TODO: implement proper error handling
	}

	return post, nil
}

func(r *PostRepository) GetPostByID(ctx context.Context, id int) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // Begin transaction
	if err != nil {
		return model.Post{}, err
	}

	defer tx.Rollback()

	var post model.Post

	// TODO: implement comment fetching etc. 
	err = tx.QueryRowContext(
	ctx,
	`
	SELECT id, title, sub_title, text, likes, created_at 
	FROM posts 
	WHERE id = ? 
	`, id).Scan(
	&post.ID, 	
	&post.Title, 	
	&post.SubTitle, 	
	&post.Text, 	
	&post.Likes, 	
	&post.CreatedAt, 	
	)

	if err != nil {
		return model.Post{}, err
	}


	if err := tx.Commit(); err != nil {
		return model.Post{}, err
	}

	return post, nil

}

func(r *PostRepository) GetAllPosts(ctx context.Context) ([]model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) 
	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	rows, err := tx.QueryContext(
	ctx, 
	`SELECT id, title, sub_title, text, likes, created_at
	FROM posts
	`,
	) 

	if err != nil {
	return nil, err
	}

	var posts []model.Post

	for rows.Next() {
		var post model.Post	

		err := rows.Scan(
		&post.ID,
		&post.Title,
		&post.SubTitle,
		&post.Text,
		&post.Likes,
		&post.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func(r *PostRepository) PatchPost(ctx context.Context, req model.PostPatchReq, id int) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) 
	if err != nil {
		return model.Post{}, err
	}

	defer tx.Rollback()

	var post model.Post
	
	err = tx.QueryRowContext(
	ctx, 
	`
	UPDATE posts SET 
	title = COALESCE(?, title),
	sub_title = COALESCE(?, sub_title),
	text = COALESCE(?, text)
	WHERE id = ? 
	RETURNING id, title, sub_title, text, likes, created_at
	`, 
	req.Title,
	req.SubTitle,
	req.Text,
	id, 
	).Scan(
	&post.ID,
	&post.Title,
	&post.SubTitle,
	&post.Text,
	&post.Likes,
	&post.CreatedAt,
	)

	if err != nil {
		return model.Post{}, err 
	}

	if err := tx.Commit(); err != nil {
		return model.Post{}, err 
	}

	return post, nil
}

func(r *PostRepository) DeletePost(ctx context.Context, id int) (string, error) {

	tx, err := r.db.BeginTx(ctx, nil) 
	if err != nil {
		return "", err
	}

	defer tx.Rollback()

	var title string

	err = tx.QueryRowContext(
	ctx, 
	`DELETE FROM posts WHERE id = ?
	RETURNING title
	`,
	id,
	).Scan(
	&title,
	) 

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return title, nil

}
