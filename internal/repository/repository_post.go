package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"forum/internal/model"
)

const (
	MaxResultsPerPage     = 10
	MaxResultsUserProfile = 50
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

func (r *PostRepository) Search(ctx context.Context, searchQuery string) ([]model.Post, error) {

	searchQuery = escapeLikeQuery(searchQuery)

	query := `
	SELECT id, title, content, created_at
	FROM posts
	WHERE title LIKE ? ESCAPE '!'
	ORDER BY created_at DESC, id DESC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		searchQuery,
	)

	if err != nil {
		return nil, fmt.Errorf("%w: Error searching posts: %w", ErrDatabase, err)
	}

	defer rows.Close()

	var posts []model.Post

	for rows.Next() {
		var post model.Post
		if err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%w: search posts: %w", ErrDatabase, err)
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: while iterating search posts: %w", ErrDatabase, err)
	}

	return posts, nil
}

func (r *PostRepository) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	tx, err := r.db.BeginTx(ctx, nil) // begin transaction
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: begin create transaction: %w", ErrDatabase, err)
	}

	defer tx.Rollback()

	var post model.Post
	var userID any // TODO: Update when ready for deployment. Issue #105
	if req.UserID > 0 {
		userID = req.UserID
	}

	row := tx.QueryRowContext(
		ctx,
		`INSERT INTO posts (user_id, title, content)
	VALUES (?, ?, ?)
	RETURNING id, COALESCE(user_id, 0), title, content, created_at
	`,
		userID,
		req.Title,
		req.Content,
	)

	err = row.Scan(
		&post.ID,
		&post.UserID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	if err != nil {
		return model.Post{}, fmt.Errorf("%w: create post: %w", ErrDatabase, err)
	}

	for _, categoryID := range req.CategoryIDs {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO post_categories (post_id, category_id)
			SELECT ?, id FROM categories WHERE id = ?`, post.ID, categoryID)
		if err != nil {
			return model.Post{}, fmt.Errorf("%w: link post categories: %w", ErrDatabase, err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return model.Post{}, fmt.Errorf("%w: count category links: %w", ErrDatabase, err)
		}
		if count == 0 {
			return model.Post{}, fmt.Errorf("%w: category %d", ErrInvalidCategory, categoryID)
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
	SELECT p.id, COALESCE(p.user_id, 0), COALESCE(u.username, ''), p.title, p.content, p.created_at
	FROM posts p
	LEFT JOIN users u ON u.id = p.user_id
	WHERE p.id = ?
	`, id).Scan(
		&post.ID,
		&post.UserID,
		&post.Author,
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

	categories, err := r.GetPostCategories(ctx, tx, id)
	if err != nil {
		return model.Post{}, fmt.Errorf("%w: error fetching categories when fetching post %d: %w", ErrDatabase, post.ID, err)
	}

	post.Categories = append(post.Categories, categories...)

	if err := tx.Commit(); err != nil {
		return model.Post{}, fmt.Errorf("%w: get post by id %d: %w", ErrDatabase, id, err)
	}

	return post, nil

}

func (r *PostRepository) GetAllPosts(ctx context.Context, sortBy string, pageOffset int64) ([]model.Post, error) {
	return r.getPosts(ctx, `
		SELECT p.id, COALESCE(p.user_id, 0), COALESCE(u.username, ''), p.title, p.content, p.created_at,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id)
		FROM posts p
		LEFT JOIN users u ON u.id = p.user_id
		`+postOrderByQueryClause(sortBy)+resultsOffsetLimitClause(MaxResultsPerPage+1, pageOffset)) // +1 for pagination. If max 10, returns 11, there's another page.
}

// GetPostsByCategory returns each post linked to the category once.
func (r *PostRepository) GetPostsByCategory(ctx context.Context, categoryID, pageOffset int64, sortBy string) ([]model.Post, error) {
	return r.getPosts(ctx, `
		SELECT p.id, COALESCE(p.user_id, 0), COALESCE(u.username, ''), p.title, p.content, p.created_at,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id)
		FROM posts p
		LEFT JOIN users u ON u.id = p.user_id
		WHERE EXISTS (
			SELECT 1 FROM post_categories pc
			WHERE pc.post_id = p.id AND pc.category_id = ?
		)
		`+postOrderByQueryClause(sortBy)+resultsOffsetLimitClause(MaxResultsPerPage+1, pageOffset), categoryID) // +1 for pagination. If max 10, returns 11, there's another page.
}

// GetFavorites returns the user's saved posts, optionally restricted to a category.
func (r *PostRepository) GetFavorites(ctx context.Context, userID, categoryID int64, sortBy string, pageOffset int64) ([]model.Post, error) {

	var limitClause string

	if pageOffset == -1 {
		pageOffset = 0
		limitClause = resultsOffsetLimitClause(MaxResultsUserProfile+1, pageOffset)
	} else {
		limitClause = resultsOffsetLimitClause(MaxResultsPerPage+1, pageOffset)
	}

	return r.getPosts(ctx, `
		SELECT p.id, COALESCE(p.user_id, 0), COALESCE(u.username, ''), p.title, p.content, p.created_at,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id)
		FROM posts p
		LEFT JOIN users u ON u.id = p.user_id
		JOIN post_favorites f ON f.post_id = p.id
		WHERE f.user_id = ?
			AND (? = 0 OR EXISTS (
				SELECT 1 FROM post_categories pc
				WHERE pc.post_id = p.id AND pc.category_id = ?
			))
		`+postOrderByQueryClause(sortBy)+limitClause, userID, categoryID, categoryID)
}

// GetLikedPosts returns posts the user currently likes, optionally restricted to a category.
func (r *PostRepository) GetLikedPosts(ctx context.Context, userID, categoryID int64, sortBy string, pageOffset int64) ([]model.Post, error) {
	return r.getPosts(ctx, `
		SELECT p.id, COALESCE(p.user_id, 0), COALESCE(u.username, ''), p.title, p.content, p.created_at,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id)
		FROM posts p
		LEFT JOIN users u ON u.id = p.user_id
		JOIN post_votes pv ON pv.post_id = p.id
		WHERE pv.user_id = ? AND pv.vote = 1
			AND (? = 0 OR EXISTS (
				SELECT 1 FROM post_categories pc
				WHERE pc.post_id = p.id AND pc.category_id = ?
			))
		`+postOrderByQueryClause(sortBy)+resultsOffsetLimitClause(MaxResultsPerPage+1, pageOffset), userID, categoryID, categoryID)
}

// GetPostsByUserID returns the user's posts, optionally restricted to a category and sorted.
func (r *PostRepository) GetPostsByUserID(ctx context.Context, userID, categoryID int64, sortBy string, pageOffset int64) ([]model.Post, error) {
	return r.getPosts(ctx, `
		SELECT p.id, COALESCE(p.user_id, 0), COALESCE(u.username, ''), p.title, p.content, p.created_at,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id)
		FROM posts p
		LEFT JOIN users u ON u.id = p.user_id
		WHERE p.user_id = ?
			AND (? = 0 OR EXISTS (
				SELECT 1 FROM post_categories pc
				WHERE pc.post_id = p.id AND pc.category_id = ?
			))
		`+postOrderByQueryClause(sortBy)+resultsOffsetLimitClause(MaxResultsPerPage+1, pageOffset), userID, categoryID, categoryID)
}

func (r *PostRepository) getPosts(ctx context.Context, query string, args ...any) ([]model.Post, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)

	if err != nil {
		return nil, fmt.Errorf("%w: get all posts: %w", ErrDatabase, err)
	}

	defer rows.Close()

	var posts []model.Post

	for rows.Next() {
		var post model.Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Author,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
			&post.CommentCount,
		)

		if err != nil {
			return nil, fmt.Errorf("%w: get all posts: %w", ErrDatabase, err)
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: get all posts: %w", ErrDatabase, err)
	}

	if err := r.GetBulkCategories(ctx, r.db, posts); err != nil {
		return nil, fmt.Errorf("%w: error fetching categories for posts: %w", ErrDatabase, err)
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
	RETURNING id, COALESCE(user_id, 0), title, content, created_at
	`,
		req.Title,
		req.Content,
		id,
	).Scan(
		&post.ID,
		&post.UserID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return model.Post{}, fmt.Errorf("%w: patch post id %d not found: %w", ErrNotFound, id, err)
		}
		return model.Post{}, fmt.Errorf("%w: patch post id %d: %w", ErrDatabase, id, err)
	}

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
	FROM categories c
	JOIN post_categories pc ON pc.category_id = c.id
	WHERE pc.post_id = ?
	ORDER BY c.name ASC, c.id ASC
	`

	rows, err := q.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, fmt.Errorf("%w: error fetching categories for post %d: %w",
			ErrDatabase, postID, err,
		)
	}

	defer rows.Close()

	categories := make([]model.Category, 0)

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

func (r *PostRepository) GetBulkCategories(ctx context.Context, q rowQuerier, posts []model.Post) error {

	if len(posts) == 0 {
		return nil
	}

	postIndexes := make(map[int64]int, len(posts))
	placeholders := make([]string, len(posts))
	args := make([]any, len(posts))

	for i := range posts {
		posts[i].Categories = make([]model.Category, 0)
		postIndexes[posts[i].ID] = i
		placeholders[i] = "?"
		args[i] = posts[i].ID
	}

	query := `
	SELECT pc.post_id, c.id, c.name
	FROM post_categories pc
	JOIN categories c ON c.id = pc.category_id
	WHERE pc.post_id IN (` + strings.Join(placeholders, ", ") + `)
	ORDER BY c.name ASC, c.id ASC
	`

	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%w: fetching categories: %w", ErrDatabase, err)
	}

	defer rows.Close()

	for rows.Next() {
		var postID int64
		var category model.Category

		if err := rows.Scan(
			&postID,
			&category.ID,
			&category.Name,
		); err != nil {
			return fmt.Errorf("%w: error scanning categories for post %d: %w", ErrDatabase, postID, err)
		}

		index, ok := postIndexes[postID]
		if !ok {
			continue
		}

		posts[index].Categories = append(posts[index].Categories, category)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("%w: iterating categories for posts: %w", ErrDatabase, err)
	}

	return nil
}
