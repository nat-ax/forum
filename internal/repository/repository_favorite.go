package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type FavoriteRepository struct {
	db *sql.DB
}

func NewFavoriteRepository(db *sql.DB) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

// Toggle adds a favorite or removes an existing one in a single transaction.
func (r *FavoriteRepository) Toggle(ctx context.Context, userID, postID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin favorite transaction: %w", ErrDatabase, err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"DELETE FROM post_favorites WHERE user_id = ? AND post_id = ?", userID, postID)
	if err != nil {
		return fmt.Errorf("%w: remove favorite: %w", ErrDatabase, err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: count removed favorites: %w", ErrDatabase, err)
	}
	if removed == 0 {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO post_favorites (user_id, post_id)
			SELECT ?, id FROM posts WHERE id = ?`, userID, postID)
		if err != nil {
			return fmt.Errorf("%w: add favorite: %w", ErrDatabase, err)
		}
		added, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("%w: count added favorites: %w", ErrDatabase, err)
		}
		if added == 0 {
			return fmt.Errorf("%w: favorite post %d", ErrNotFound, postID)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit favorite: %w", ErrDatabase, err)
	}
	return nil
}

// Contains reports whether this user has saved the post.
func (r *FavoriteRepository) Contains(ctx context.Context, userID, postID int64) (bool, error) {
	var saved bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM post_favorites WHERE user_id = ? AND post_id = ?
		)`, userID, postID).Scan(&saved)
	if err != nil {
		return false, fmt.Errorf("%w: check favorite: %w", ErrDatabase, err)
	}
	return saved, nil
}
