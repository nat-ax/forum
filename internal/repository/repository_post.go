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

func (r *PostRepository) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	defer tx.Rollback()

	var post model.Post

	row := tx.QueryRowContext(
		ctx,
		`INSERT INTO posts (title, content)
	VALUES (?, ?, ?)
	RETURNING id, title, content, created_at
	`,
		req.Title,
		req.Content,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Post{}, ErrNotFound
		}
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	err = row.Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	if err := tx.Commit(); err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	return post, nil
}

func (r *PostRepository) GetPostByID(ctx context.Context, id int) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // Begin transaction
	if err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	defer tx.Rollback()

	var post model.Post

	err = tx.QueryRowContext(
		ctx,
		`
	SELECT id, title, content, created_at 
	FROM posts 
	WHERE id = ? 
	`, id).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	if err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	if err := tx.Commit(); err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	return post, nil

}

func (r *PostRepository) GetAllPosts(ctx context.Context) ([]model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return nil, errors.Join(ErrDatabase, err)
	}

	defer tx.Rollback()

	rows, err := tx.QueryContext(
		ctx,
		`SELECT id, title, content,  created_at
	FROM posts
	`,
	)

	if err != nil {
		return nil, errors.Join(ErrDatabase, err)
	}

	var posts []model.Post

	for rows.Next() {
		var post model.Post

		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)

		if err != nil {
			return nil, errors.Join(ErrDatabase, err)
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostRepository) PatchPost(ctx context.Context, req model.PostPatchReq, id int) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	defer tx.Rollback()

	var post model.Post

	err = tx.QueryRowContext(
		ctx,
		`
	UPDATE posts SET 
	title = COALESCE(?, title),
	content = COALESCE(?, content)
	WHERE id = ? 
	RETURNING id, title, content, created_at
	`,
		req.Title,
		req.Content,
		id,
	).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return model.Post{}, ErrNotFound
		}
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	if err := tx.Commit(); err != nil {
		return model.Post{}, errors.Join(ErrDatabase, err)
	}

	return post, nil
}

func (r *PostRepository) DeletePost(ctx context.Context, id int) (string, error) {

	tx, err := r.db.BeginTx(ctx, nil) // start transaction
	if err != nil {
		return "", errors.Join(ErrDatabase, err)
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
		if err == sql.ErrNoRows {
			return "", ErrNotFound
		}
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", errors.Join(ErrDatabase, err)
	}

	return title, nil

}
