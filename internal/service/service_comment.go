package service

import (
	"context"
	"errors"
	"fmt"

	"forum/internal/model"
	"forum/internal/repository"
)

type CommentService struct {
	repo *repository.CommentRepository
}

func NewCommentService(repo *repository.CommentRepository) *CommentService {
	return &CommentService{
		repo: repo,
	}
}

func (s *CommentService) Create(ctx context.Context, req model.CommentReq, postID int64) (model.Comment, error) {

	if err := validateID(postID); err != nil {
		return model.Comment{}, fmt.Errorf("%w: Invalid ID in request %w", ErrInvalidInput, err)
	}

	comment, err := s.repo.Create(ctx, req, postID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Comment{}, fmt.Errorf("%w: create comment, post ID %d not found: %w", ErrNotFound, postID, err)
		}
		return model.Comment{}, fmt.Errorf("%w: create comment %w", ErrInternal, err)
	}

	return comment, nil
}

func (s *CommentService) GetByPostID(ctx context.Context, postID int64) ([]model.Comment, error) {

	if err := validateID(postID); err != nil {
		return nil, fmt.Errorf("%w: Invalid ID in request %w", ErrInvalidInput, err)
	}

	comments, err := s.repo.GetByPostID(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("%w: get comment %w", ErrInternal, err)
	}

	return comments, nil
}

func (s *CommentService) Patch(ctx context.Context, req model.CommentPatchReq, commentID int64) (model.Comment, error) {

	if err := validateID(commentID); err != nil {
		return model.Comment{}, fmt.Errorf("%w: Invalid ID in request %w", ErrInvalidInput, err)
	}

	comment, err := s.repo.Patch(ctx, req, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Comment{}, fmt.Errorf("%w: get post by id: %w", ErrNotFound, err)
		}
		return model.Comment{}, fmt.Errorf("%w: patch comment %w", ErrInternal, err)
	}

	return comment, nil
}

func (s *CommentService) Delete(ctx context.Context, commentID int64) error {

	if err := validateID(commentID); err != nil {
		return fmt.Errorf("%w: Invalid ID in request %w", ErrInvalidInput, err)
	}

	err := s.repo.Delete(ctx, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: get post by id: %w", ErrNotFound, err)
		}
		return fmt.Errorf("%w: delete comment %w", ErrInternal, err)
	}

	return nil
}
