package service

import (
	"context"
	"errors"
	"fmt"

	"forum/internal/model"
	"forum/internal/repository"
)

type VoteService struct {
	repo  *repository.VoteRepository
	users *repository.UserRepository
}

func NewVoteService(repo *repository.VoteRepository, users *repository.UserRepository) *VoteService {
	return &VoteService{repo: repo, users: users}
}

// Toggle validates the voter and toggles a post or comment reaction.
func (s *VoteService) Toggle(ctx context.Context, userID, targetID int64, vote int, comment bool) (int64, error) {
	if targetID <= 0 || (vote != 1 && vote != -1) {
		return 0, ErrInvalidInput
	}
	if userID <= 0 {
		return 0, ErrUnauthorized
	}
	if _, err := s.users.GetByID(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return 0, ErrUnauthorized
		}
		return 0, fmt.Errorf("%w: get voter: %w", ErrInternal, err)
	}
	var postID int64
	var err error
	if comment {
		postID, err = s.repo.ToggleComment(ctx, userID, targetID, vote)
	} else {
		postID, err = s.repo.TogglePost(ctx, userID, targetID, vote)
	}
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return 0, ErrNotFound
		}
		return 0, fmt.Errorf("%w: toggle vote: %w", ErrInternal, err)
	}
	return postID, nil
}

func (s *VoteService) PostSummaries(ctx context.Context, userID, postID int64) (map[int64]model.VoteSummary, error) {
	summaries, err := s.repo.PostSummaries(ctx, userID, postID)
	if err != nil {
		return nil, fmt.Errorf("%w: post vote summaries: %w", ErrInternal, err)
	}
	return summaries, nil
}

func (s *VoteService) CommentSummaries(ctx context.Context, userID, postID int64) (map[int64]model.VoteSummary, error) {
	summaries, err := s.repo.CommentSummaries(ctx, userID, postID)
	if err != nil {
		return nil, fmt.Errorf("%w: comment vote summaries: %w", ErrInternal, err)
	}
	return summaries, nil
}
