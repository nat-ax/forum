package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"forum/internal/model"
)

type CommentRepository struct {
	db *sql.DB
}

func NewCommentRepository(db *sql.DB) *CommentRepository {
	return &CommentRepository{
		db: db,
	}
}

func (r *CommentRepository) Create(ctx context.Context, req model.CommentReq, postID int64) (model.Comment, error) {

	if req.ParentID != nil {
		var exists bool

		err := r.db.QueryRowContext(
			ctx,
			`SELECT EXISTS (
		SELECT 1 
		FROM comments
		WHERE id = ? 
			AND post_id = ? 
		)
		`,
			*req.ParentID,
			postID,
		).Scan(&exists)

		if err != nil {
			return model.Comment{}, fmt.Errorf("%w: validate parent comment: %w", ErrDatabase, err)
		}

		if !exists {
			return model.Comment{}, fmt.Errorf("%w: parent comment %d doesn't belong to post %d",
				ErrNotFound, *req.ParentID, postID)
		}
	}

	var comment model.Comment

	var parentID sql.NullInt64

	row := r.db.QueryRowContext(
		ctx,
		`
	INSERT INTO comments (post_id, user_id, parent_id, content)
	VALUES (?, ?, ?, ?)
	RETURNING id, post_id, COALESCE(user_id, 0), parent_id, content, created_at
	`,
		postID,
		req.UserID,
		req.ParentID,
		req.Content,
	)
	if err := row.Scan(
		&comment.ID,
		&comment.PostID,
		&comment.UserID,
		&parentID,
		&comment.Content,
		&comment.CreatedAt,
	); err != nil {
		return model.Comment{}, fmt.Errorf("%w, error creating comment: %w", ErrDatabase, err)
	}

	if parentID.Valid {
		comment.ParentID = &parentID.Int64
	}

	return comment, nil
}

func (r *CommentRepository) GetByPostID(ctx context.Context, postID int64) ([]model.Comment, error) {

	comments := make([]model.Comment, 0)

	rows, err := r.db.QueryContext(
		ctx,
		`
	SELECT c.id, c.post_id, COALESCE(c.user_id, 0), COALESCE(u.username, ''),
		c.parent_id, c.content, c.created_at
	FROM comments c
	LEFT JOIN users u ON u.id = c.user_id
	WHERE c.post_id = ?
	ORDER BY c.created_at ASC, c.id ASC
	`, postID)

	if err != nil {
		return nil, fmt.Errorf("%w, error fetching all comments: %w", ErrDatabase, err)
	}

	defer rows.Close()

	for rows.Next() {
		var comment model.Comment
		var parentID sql.NullInt64
		if err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.UserID,
			&comment.Author,
			&parentID,
			&comment.Content,
			&comment.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%w: error scanning comments: %w", ErrDatabase, err)
		}

		if parentID.Valid {
			comment.ParentID = &parentID.Int64
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: error fetching all comments: %w", ErrDatabase, err)
	}

	return comments, nil
}

func (r *CommentRepository) Patch(ctx context.Context, req model.CommentPatchReq, commentID int64) (model.Comment, error) {

	var comment model.Comment

	var parentID sql.NullInt64

	err := r.db.QueryRowContext(
		ctx,
		`
	UPDATE comments SET 
	content = COALESCE(?, content)
	WHERE id = ? 
	RETURNING id, post_id, parent_id, content, created_at
	`,
		req.Content,
		commentID,
	).Scan(
		&comment.ID,
		&comment.PostID,
		&parentID,
		&comment.Content,
		&comment.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Comment{}, fmt.Errorf("%w, error patching comment id %d: %w", ErrNotFound, commentID, err)
		}
		return model.Comment{}, fmt.Errorf("%w, error patching comment id %d: %w", ErrDatabase, commentID, err)
	}

	if parentID.Valid {
		comment.ParentID = &parentID.Int64
	}

	return comment, nil
}

func (r *CommentRepository) Delete(ctx context.Context, commentID int64) error {

	res, err := r.db.ExecContext(
		ctx,
		`
	DELETE FROM comments
	WHERE id = ? 
	`, commentID)

	if err != nil {
		return fmt.Errorf("%w: error deleting comment id %d: %w", ErrDatabase, commentID, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: error deleting comment id %d: %w", ErrDatabase, commentID, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: error deleting comment, id %d not found", ErrNotFound, commentID)
	}

	return nil
}
