package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

type rowQuerier interface {
	QueryContext(
	context.Context, 
	string, 
	...any,
	) (*sql.Rows, error)
}


func (r *PostRepository) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: begin create transaction: %w", ErrDatabase, err)
	}

	defer tx.Rollback()

	var post model.Post

	row := tx.QueryRowContext(
		ctx,
		`INSERT INTO posts (title, content)
	VALUES (?, ?)
	RETURNING id, title, content, created_at
	`,
		req.Title,
		req.Content,
	)

	err = row.Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	if err != nil {
		return model.Post{}, fmt.Errorf("%w: create post: %w", ErrDatabase, err)
	}

	query := `
	INSERT INTO post_category (post_id, category_id)
	VALUES (?, ?)
	`

	for _, id := range req.CategoryIDs {

		_, err := tx.ExecContext(ctx, query, post.ID, id)

		if err != nil {
			return model.Post{}, fmt.Errorf(
				"%w: inserting category %d to post %d at create post: %w",
				ErrDatabase,
				id,
				post.ID,
				err,
			)
		}
	}

	categories, err := r.GetPostCategories(ctx, tx, post.ID)
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: error fetching categories when creating post %d: %w", ErrDatabase, post.ID, err)
	}

	post.Categories = append(post.Categories, categories...)

	if err := tx.Commit(); err != nil {
		return model.Post{}, fmt.Errorf("%w: create post: %w", ErrDatabase, err)
	}

	return post, nil
}

func (r *PostRepository) GetPostByID(ctx context.Context, id int64) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // Begin transaction
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: get post by id %d: %w", ErrDatabase, id, err)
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
		if errors.Is(err, sql.ErrNoRows) {
			return model.Post{}, fmt.Errorf("%w: get post by id %d: %w", ErrNotFound, id, err)
		}
		return model.Post{}, fmt.Errorf("%w: get post by id %d: %w", ErrDatabase, id, err)
	}

	categories, err := r.GetPostCategories(ctx, tx, post.ID)
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: fetching categories for post %d: %w", ErrDatabase, post.ID, err)
	}

	post.Categories = append(post.Categories, categories...)

	if err := tx.Commit(); err != nil {
		return model.Post{}, fmt.Errorf("%w: get post by id %d: %w", ErrDatabase, id, err)
	}

	return post, nil

}

func (r *PostRepository) GetByCategory(ctx context.Context, categoryID int64) ([]model.Post, error) {

	var posts []model.Post

	query := `
	SELECT p.id, p.title, p.content, p.created_at 
	FROM posts p 
	JOIN post_category pc 
	ON pc.post_id = p.id
	WHERE pc.category_id = ?
	ORDER BY p.created_at DESC, p.id DESC
	`
	rows, err := r.db.QueryContext(
		ctx,
		query,
		categoryID,
	)

	if err != nil {
		return nil, fmt.Errorf("%w: Error fetching posts by categoryID: %d: %w", ErrDatabase, categoryID, err)
	}

	defer rows.Close()

	for rows.Next() {
		var post model.Post

		if err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf(
				"%w: scanning posts: %d: %w",
				ErrDatabase,
				categoryID,
				err,
			)
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"%w: error iterating posts for category %d: %w",
			ErrDatabase,
			categoryID,
			err,
		)
	}

	return posts, nil
}

func (r *PostRepository) GetAllPosts(ctx context.Context) ([]model.Post, error) {

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, title, content, created_at
	FROM posts
	ORDER BY created_at DESC, id DESC
	`,
	)

	if err != nil {
		return nil, fmt.Errorf("%w: get all posts: %w", ErrDatabase, err)
	}

	defer rows.Close()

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
			return nil, fmt.Errorf("%w: get all posts: %w", ErrDatabase, err)
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: get all posts: %w", ErrDatabase, err)
	}

	return posts, nil
}

func (r *PostRepository) PatchPost(ctx context.Context, req model.PostPatchReq, id int64) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: patch post id %d: %w", ErrDatabase, id, err)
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
		if errors.Is(err, sql.ErrNoRows) {
			return model.Post{}, fmt.Errorf("%w: patch post id %d not found: %w", ErrNotFound, id, err)
		}
		return model.Post{}, fmt.Errorf("%w: patch post id %d: %w", ErrDatabase, id, err)
	}

	if req.CategoryIDs != nil {

		query := `DELETE FROM post_category WHERE post_id = ?`
		_, err := tx.ExecContext(ctx, query, post.ID)
		if err != nil {
			return model.Post{}, fmt.Errorf(
				"%w: : error deleting when post %d categories: %w",
				ErrDatabase,
				post.ID,
				err,
			)
		}

		query = `
		INSERT INTO post_category (post_id, category_id)
		VALUES (?, ?)
		`
		for _, categoryID := range req.CategoryIDs {
			_, err := tx.ExecContext(ctx, query, categoryID, post.ID)
			if err != nil {
				return model.Post{}, fmt.Errorf(
					"%w: inserting category %d to post %d at patch post: %w",
					ErrDatabase,
					categoryID,
					post.ID,
					err,
				)
			}
		}
	}

	categories, err := r.GetPostCategories(ctx, tx, post.ID)
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: patch post id %d, fetching categories failed: %w", ErrDatabase, id, err)
	}

	post.Categories = append(post.Categories, categories...)

	if err := tx.Commit(); err != nil {
		return model.Post{}, fmt.Errorf("%w: patch post id %d: %w", ErrDatabase, id, err)
	}

	return post, nil
}

func (r *PostRepository) DeletePost(ctx context.Context, id int64) (string, error) {

	tx, err := r.db.BeginTx(ctx, nil) // start transaction
	if err != nil {
		return "", fmt.Errorf("%w: delete post id %d: %w", ErrDatabase, id, err)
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
			return "", fmt.Errorf("%w: delete post id %d not found: %w", ErrNotFound, id, err)
		}
		return "", fmt.Errorf("%w: delete post id %d: %w", ErrDatabase, id, err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("%w: delete post id %d: %w", ErrDatabase, id, err)
	}

	return title, nil
}

func (r *PostRepository) GetPostCategories(
	ctx context.Context,
	q rowQuerier, 
	postID int64) ([]model.Category, error) {
	
	query := `
	SELECT c.id, c.name 
	FROM categories
	JOIN post_category pc ON pc.category_id = c.id
	WHERE pc.post_id = ? 
	ORDER BY c.name ASC, c.id ASC 
	`

	var categories []model.Category

	rows, err := q.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, fmt.Errorf("%w: error fetching categories for post %d: %w", 
			ErrDatabase, 
			postID, 
			err,
		)
	}

	defer rows.Close()
	
	for rows.Next() {
		var category model.Category
		if err := rows.Scan(
		&category.ID,	
		&category.Name,
		); err != nil {
			return nil, fmt.Errorf("%w: error iterating categories for post %d: %w", ErrDatabase, postID, err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: error fetching categories for post %d: %w", ErrDatabase, postID, err)
	}

	return categories, nil
}

