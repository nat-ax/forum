package service

import (
	"context"
	"errors"
	"fmt"

	"forum/internal/model"
	"forum/internal/repository"
)

type FavoriteService struct {
	repo  *repository.FavoriteRepository
	users *repository.UserRepository
	posts *repository.PostRepository
}

func NewFavoriteService(repo *repository.FavoriteRepository, users *repository.UserRepository, posts *repository.PostRepository) *FavoriteService {
	return &FavoriteService{repo: repo, users: users, posts: posts}
}

// requireUser follows the project's temporary session convention and checks user existence.
func (s *FavoriteService) requireUser(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return ErrUnauthorized
	}
	if _, err := s.users.GetByID(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrUnauthorized
		}
		return fmt.Errorf("%w: get favorite user: %w", ErrInternal, err)
	}
	return nil
}

// Toggle saves or removes a post for an existing signed-in user.
func (s *FavoriteService) Toggle(ctx context.Context, userID, postID int64) error {
	if postID <= 0 {
		return ErrInvalidInput
	}
	if err := s.requireUser(ctx, userID); err != nil {
		return err
	}
	if err := s.repo.Toggle(ctx, userID, postID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("%w: toggle favorite: %w", ErrInternal, err)
	}
	return nil
}

// Contains lets visitors view a post without a selected favorite button.
func (s *FavoriteService) Contains(ctx context.Context, userID, postID int64) (bool, error) {
	if userID <= 0 {
		return false, nil
	}
	saved, err := s.repo.Contains(ctx, userID, postID)
	if err != nil {
		return false, fmt.Errorf("%w: favorite state: %w", ErrInternal, err)
	}
	return saved, nil
}

// GetPosts loads only this user's favorites; categoryID zero includes all categories.
func (s *FavoriteService) GetPosts(ctx context.Context, userID, categoryID int64, sort string) ([]model.Post, error) {
	if categoryID < 0 {
		return nil, ErrInvalidInput
	}
	if err := s.requireUser(ctx, userID); err != nil {
		return nil, err
	}
	order := "DESC"
	if sort == "date-asc" {
		order = "ASC"
	}
	posts, err := s.posts.GetFavorites(ctx, userID, categoryID, order)
	if err != nil {
		return nil, fmt.Errorf("%w: get favorite posts: %w", ErrInternal, err)
	}
	return posts, nil
}
