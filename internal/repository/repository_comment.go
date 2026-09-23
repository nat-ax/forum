package repository

import (
	"context"
	"database/sql"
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

func (r *CommentRepository) CreateComment(ctx context.Context, req model.CommentReq, postID int) (model.Comment, error) {

	var comment model.Comment

	row := r.db.QueryRowContext(
		ctx,
		`
	INSERT INTO comments (post_id, content)
	VALUES (?, ?)
	RETURNING id, post_id, content, created_at
	`,
		&postID,
		&req.Content,
	)
	err := row.Scan(
		&comment.ID,
		&comment.PostID,
		&comment.Content,
		&comment.CreatedAt,
	)

	if err != nil {
		return model.Comment{}, fmt.Errorf("%w, error creating comment: %w", ErrDatabase, err)
	}

	return comment, nil
}

func (r *CommentRepository) GetComments(ctx context.Context, postID int) ([]model.Comment, error) {

	var comments []model.Comment

	rows, err := r.db.QueryContext(
		ctx,
		`
	SELECT id, post_id, content, created_at
	FROM comments
	WHERE post_id = ? 
	`, postID)

	if err != nil {
		return nil, fmt.Errorf("%w, error fetching all comments: %w", ErrDatabase, err)
	}

	for rows.Next() {
		var comment model.Comment
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.Content,
			&comment.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("%w: Error fetching all comments: %w", ErrDatabase, err)
		}

		comments = append(comments, comment)
	}

	return comments, nil
}

func (r *CommentRepository) PatchComment(ctx context.Context, req model.CommentPatchReq, commentID int) (model.Comment, error) {

	var comment model.Comment

	err := r.db.QueryRowContext(
		ctx,
		`
	UPDATE comments SET 
	content = COALESCE(?, content)
	WHERE id = ? 
	RETURNING content, created_at
	`,
		&req.Content,
		commentID,
	).Scan(
		&comment.Content,
		&comment.CreatedAt,
	)

	if err != nil {
		return model.Comment{}, fmt.Errorf("%w, error patching comment id %d: %w", ErrDatabase, commentID, err)
	}

	return comment, nil
}

func (r *CommentRepository) DeleteComment(ctx context.Context, commentID int) error {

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
		return fmt.Errorf("%w: error deleting comment, id %d not found: %w", ErrNotFound, commentID, err)
	}

	return nil

}
