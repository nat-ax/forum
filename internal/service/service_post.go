package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"forum/internal/model"
	"forum/internal/repository"
)

type PostService struct {
	repo *repository.PostRepository
}

func NewPostService(repo *repository.PostRepository) *PostService {
	return &PostService{
		repo: repo,
	}
}

func (s *PostService) Search(ctx context.Context, searchQuery string) ([]model.Post, error) {

	searchQuery = strings.TrimSpace(searchQuery)
	if searchQuery == "" {
		return nil, fmt.Errorf("%w: search query cannot be empty", ErrInvalidInput)
	}

	if len(searchQuery) > 200 {
		return nil, fmt.Errorf("%w: search query exceeds 200 characters", ErrInvalidInput)
	}

	posts, err := s.repo.Search(ctx, searchQuery)
	if err != nil {
		return nil, fmt.Errorf("%w: error searching posts: %w", ErrInternal, err)
	}

	return posts, nil
}

func (s *PostService) Create(ctx context.Context, req model.PostReq) (model.Post, error) {
	if req.UserID <= 0 {
		return model.Post{}, fmt.Errorf("%w: user not authenticated", ErrUnauthorized)
	}

	title := strings.TrimSpace(req.Title)

	if title == "" {
		return model.Post{}, fmt.Errorf("%w: invalid title: empty", ErrInvalidInput)
	}

	if len(title) > 350 {
		return model.Post{}, fmt.Errorf(
			"%w: title in request too long, max 350, current %d",
			ErrInvalidInput,
			len(title))
	}

	if len(req.Content) > 35000 {
		return model.Post{}, fmt.Errorf(
			"%w: content in request too long, max 35000, current %d",
			ErrInvalidInput,
			len(req.Content),
		)
	}

	if len(req.CategoryIDs) == 0 {
		return model.Post{}, ErrInvalidCategory
	}
	categoryIDs := make([]int64, 0, len(req.CategoryIDs))
	seen := make(map[int64]bool)
	for _, id := range req.CategoryIDs {
		if id <= 0 {
			return model.Post{}, ErrInvalidCategory
		}
		if !seen[id] {
			categoryIDs = append(categoryIDs, id)
			seen[id] = true
		}
	}
	req.Title = title
	req.CategoryIDs = categoryIDs
	newPost, err := s.repo.CreatePost(ctx, req)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidCategory) {
			return model.Post{}, fmt.Errorf("%w: %w", ErrInvalidCategory, err)
		}
		return model.Post{}, fmt.Errorf("%w: create post: %w", ErrInternal, err)
	}

	return newPost, nil
}

func (s *PostService) GetByID(ctx context.Context, id int64) (model.Post, error) {

	if id <= 0 {
		return model.Post{}, fmt.Errorf("%w: invalid id in request: %d", ErrInvalidInput, id)
	}

	post, err := s.repo.GetPostByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Post{}, fmt.Errorf("%w: get post by id: %w", ErrNotFound, err)
		}
		return model.Post{}, fmt.Errorf("%w: get post by id: %w", ErrInternal, err)
	}

	return post, nil
}

func (s *PostService) GetAll(ctx context.Context, sort string, pageOffset int64) ([]model.Post, error) {
	posts, err := s.repo.GetAllPosts(ctx, sort, pageOffset)
	if err != nil {
		return nil, fmt.Errorf("%w: get all posts: %w", ErrInternal, err)
	}

	return posts, nil
}

// GetByCategory returns posts associated with a valid category ID.
func (s *PostService) GetByCategory(ctx context.Context, categoryID, pageOffset int64, sort string) ([]model.Post, error) {
	if categoryID <= 0 {
		return nil, ErrInvalidCategory
	}
	posts, err := s.repo.GetPostsByCategory(ctx, categoryID, pageOffset, sort)
	if err != nil {
		return nil, fmt.Errorf("%w: get posts by category: %w", ErrInternal, err)
	}
	return posts, nil
}

// GetLiked returns the current user's liked posts, with optional category filtering and sorting.
func (s *PostService) GetLiked(ctx context.Context, userID, categoryID int64, sort string, pageOffset int64) ([]model.Post, error) {
	if userID <= 0 {
		return nil, ErrUnauthorized
	}
	if categoryID < 0 {
		return nil, ErrInvalidCategory
	}
	posts, err := s.repo.GetLikedPosts(ctx, userID, categoryID, sort, pageOffset)
	if err != nil {
		return nil, fmt.Errorf("%w: get liked posts: %w", ErrInternal, err)
	}
	return posts, nil
}

// GetCreated returns the current user's posts, with optional category filtering and sorting.
func (s *PostService) GetCreated(ctx context.Context, userID, categoryID int64, sort string, pageOffset int64) ([]model.Post, error) {
	if userID <= 0 {
		return nil, ErrUnauthorized
	}
	if categoryID < 0 {
		return nil, ErrInvalidCategory
	}
	posts, err := s.repo.GetPostsByUserID(ctx, userID, categoryID, sort, pageOffset)
	if err != nil {
		return nil, fmt.Errorf("%w: get created posts: %w", ErrInternal, err)
	}
	return posts, nil
}

func (s *PostService) GetByUserID(ctx context.Context, userID int64) ([]model.Post, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: invalid user id %d", ErrInvalidInput, userID)
	}

	// Page offset -1 changes max limit for posts to higher limit
	posts, err := s.repo.GetPostsByUserID(ctx, userID, 0, "date-desc", -1)
	if err != nil {
		return nil, fmt.Errorf("%w: get posts by user id: %w", ErrInternal, err)
	}

	return posts, nil
}

func (s *PostService) Patch(ctx context.Context, req model.PostPatchReq, id int64) (model.Post, error) {

	if id <= 0 {
		return model.Post{}, fmt.Errorf("%w: invalid id in request: %d", ErrInvalidInput, id)
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)

		if title == "" {
			return model.Post{}, fmt.Errorf("%w: invalid title: empty", ErrInvalidInput)
		}

		if len(title) > 350 {
			return model.Post{}, fmt.Errorf(
				"%w: title in request too long, max 350, current %d",
				ErrInvalidInput,
				len(title))
		}
		req.Title = &title
	}

	if req.Content != nil {
		if len(*req.Content) > 35000 {
			return model.Post{}, fmt.Errorf(
				"%w: content in request too long, max 35000, current %d",
				ErrInvalidInput,
				len(*req.Content))
		}
	}

	post, err := s.repo.PatchPost(ctx, req, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Post{}, fmt.Errorf("%w: patch post by id: %w", ErrNotFound, err)
		}
		return model.Post{}, fmt.Errorf("%w: patch post: %w", ErrInternal, err)
	}

	return post, nil
}

func (s *PostService) Delete(ctx context.Context, id int64) (string, error) {

	if id <= 0 {
		return "", fmt.Errorf("%w: invalid id in request: %d", ErrInvalidInput, id)
	}

	title, err := s.repo.DeletePost(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", fmt.Errorf("%w: delete post by id: %w", ErrNotFound, err)
		}
		return "", fmt.Errorf("%w: delete post: %w", ErrInternal, err)
	}

	return title, nil
}
