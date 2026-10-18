package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"forum/internal/model"
)

type VoteRepository struct {
	db *sql.DB
}

func NewVoteRepository(db *sql.DB) *VoteRepository {
	return &VoteRepository{db: db}
}

// TogglePost toggles the user's reaction and returns the post ID.
func (r *VoteRepository) TogglePost(ctx context.Context, userID, postID int64, vote int) (int64, error) {
	return r.toggle(ctx, "post_votes", "post_id", "SELECT id FROM posts WHERE id = ?", userID, postID, vote)
}

// ToggleComment toggles the user's reaction and returns the comment's parent post ID.
func (r *VoteRepository) ToggleComment(ctx context.Context, userID, commentID int64, vote int) (int64, error) {
	return r.toggle(ctx, "comment_votes", "comment_id", "SELECT post_id FROM comments WHERE id = ?", userID, commentID, vote)
}

// toggle uses only table/column names supplied by the two methods above.
func (r *VoteRepository) toggle(ctx context.Context, table, column, targetQuery string, userID, targetID int64, vote int) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%w: begin vote transaction: %w", ErrDatabase, err)
	}
	defer tx.Rollback()

	// Write first to acquire SQLite's write lock before reading or switching a vote.
	result, err := tx.ExecContext(ctx,
		"DELETE FROM "+table+" WHERE user_id = ? AND "+column+" = ? AND vote = ?",
		userID, targetID, vote)
	if err != nil {
		return 0, fmt.Errorf("%w: remove matching vote: %w", ErrDatabase, err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("%w: count removed votes: %w", ErrDatabase, err)
	}

	var postID int64
	if err := tx.QueryRowContext(ctx, targetQuery, targetID).Scan(&postID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%w: vote target", ErrNotFound)
		}
		return 0, fmt.Errorf("%w: get vote target: %w", ErrDatabase, err)
	}
	if removed == 0 {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO "+table+" (user_id, "+column+", vote) VALUES (?, ?, ?) "+
				"ON CONFLICT (user_id, "+column+") DO UPDATE SET vote = excluded.vote, created_at = CURRENT_TIMESTAMP",
			userID, targetID, vote)
		if err != nil {
			return 0, fmt.Errorf("%w: save vote: %w", ErrDatabase, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%w: commit vote: %w", ErrDatabase, err)
	}
	return postID, nil
}

// PostSummaries loads totals in one query. A zero postID includes all posts.
func (r *VoteRepository) PostSummaries(ctx context.Context, userID, postID int64) (map[int64]model.VoteSummary, error) {
	return r.summaries(ctx, `
		SELECT post_id,
			SUM(CASE WHEN vote = 1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN vote = -1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN user_id = ? THEN vote ELSE 0 END)
		FROM post_votes
		WHERE (? = 0 OR post_id = ?)
		GROUP BY post_id`, userID, postID, postID)
}

// CommentSummaries loads reactions for all comments on a post in one query.
func (r *VoteRepository) CommentSummaries(ctx context.Context, userID, postID int64) (map[int64]model.VoteSummary, error) {
	return r.summaries(ctx, `
		SELECT v.comment_id,
			SUM(CASE WHEN v.vote = 1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN v.vote = -1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN v.user_id = ? THEN v.vote ELSE 0 END)
		FROM comment_votes v
		JOIN comments c ON c.id = v.comment_id
		WHERE c.post_id = ?
		GROUP BY v.comment_id`, userID, postID)
}

func (r *VoteRepository) summaries(ctx context.Context, query string, args ...any) (map[int64]model.VoteSummary, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: get vote summaries: %w", ErrDatabase, err)
	}
	defer rows.Close()
	summaries := make(map[int64]model.VoteSummary)
	for rows.Next() {
		var id int64
		var summary model.VoteSummary
		if err := rows.Scan(&id, &summary.Likes, &summary.Dislikes, &summary.UserVote); err != nil {
			return nil, fmt.Errorf("%w: scan vote summary: %w", ErrDatabase, err)
		}
		summaries[id] = summary
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: read vote summaries: %w", ErrDatabase, err)
	}
	return summaries, nil
}
