package service

import (
	"context"
	"errors"
	"fmt"
	"forum/internal/model"
	"forum/internal/repository"
)

type UserService struct {
	user *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo}
}

// GetByID retrieves a user by ID.
// It returns ErrInvalidInput if id <= 0,
// ErrNotFound if the user does not exist,
// or ErrInternal if retrieval fails.
func (s *UserService) GetByID(ctx context.Context, id int64) (model.User, error) {
	if id <= 0 {
		return model.User{}, fmt.Errorf("%w: user id must be a positive integer, got %d", ErrInvalidInput, id)
	}

	user, err := s.user.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.User{}, fmt.Errorf("%w: user id %d", ErrNotFound, id)
		}
		return model.User{}, fmt.Errorf("%w: get user id %d: %v", ErrInternal, id, err)
	}

	return user, nil
}
