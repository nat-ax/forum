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

	newPost, err := s.repo.CreatePost(ctx, req)
	if err != nil {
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

func (s *PostService) GetAll(ctx context.Context) ([]model.Post, error) {

	posts, err := s.repo.GetAllPosts(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: get all posts: %w", ErrInternal, err)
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
