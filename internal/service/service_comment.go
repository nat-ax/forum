package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
		return model.Comment{}, fmt.Errorf("create comment with post id: %w", err)
	}
	if err := validateID(req.UserID); err != nil {
		return model.Comment{}, fmt.Errorf("create comment with user id: %w", err)
	}
	if req.ParentID != nil {
		if err := validateID(*req.ParentID); err != nil {
			return model.Comment{}, fmt.Errorf("create comment with parent id: %w", err)
		}
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" || len(req.Content) > 35000 {
		return model.Comment{}, fmt.Errorf("create comment: %w", ErrInvalidInput)
	}

	comment, err := s.repo.Create(ctx, req, postID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Comment{}, fmt.Errorf("create comment: %w: post with id %d", ErrNotFound, postID)
		}
		return model.Comment{}, fmt.Errorf("%w: create comment: %w", ErrInternal, err)
	}

	return comment, nil
}

func (s *CommentService) GetByPostID(ctx context.Context, postID int64) ([]*model.Comment, error) {

	if err := validateID(postID); err != nil {
		return nil, fmt.Errorf("get comments by post id: %w", err)
	}

	comments, err := s.repo.GetByPostID(ctx, postID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("get comments: %w: post with id %d", ErrNotFound, postID)
		}
		return nil, fmt.Errorf("%w: get comments: %w", ErrInternal, err)
	}

	commentTree := buildCommentTree(comments)

	return commentTree, nil
}

func (s *CommentService) Patch(ctx context.Context, req model.CommentPatchReq, commentID int64) (model.Comment, error) {

	if err := validateID(commentID); err != nil {
		return model.Comment{}, fmt.Errorf("patch comment: %w", err)
	}

	comment, err := s.repo.Patch(ctx, req, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Comment{}, fmt.Errorf("%w: comment with id %d", ErrNotFound, commentID)
		}
		return model.Comment{}, fmt.Errorf("%w: patch comment: %w", ErrInternal, err)
	}

	return comment, nil
}

func (s *CommentService) Delete(ctx context.Context, commentID int64) error {

	if err := validateID(commentID); err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}

	err := s.repo.Delete(ctx, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: comment with id %d", ErrNotFound, commentID)
		}
		return fmt.Errorf("%w: delete comment: %w", ErrInternal, err)
	}

	return nil
}

func buildCommentTree(comments []model.Comment) []*model.Comment {

	commentsByID := make(map[int64]*model.Comment, len(comments))

	for i := range comments {
		comments[i].Replies = make([]*model.Comment, 0)
		commentsByID[comments[i].ID] = &comments[i]
	}

	commentTree := make([]*model.Comment, 0)
	for i := range comments {
		if comments[i].ParentID == nil {
			commentTree = append(commentTree, &comments[i])
			continue
		}

		parent, exist := commentsByID[*comments[i].ParentID]
		if !exist {
			continue
		}
		comments[i].ReplyToUsername = parent.Author
		parent.Replies = append(parent.Replies, &comments[i])
	}

	return commentTree
}
