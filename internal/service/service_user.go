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

// Create creates a new unique user.
// It returns ErrInvalidInput if username or email is invalid,
// ErrConflict (or ErrEmailConflict/ErrUsernameConflict) if already taken,
// or ErrInternal if creation fails.
func (s *UserService) Create(ctx context.Context, input model.CreateUser) (int64, error) {
	username, err := validateUsername(input.Username)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}

	email, err := validateEmail(input.Email)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}

	id, err := s.user.Create(ctx, email, username)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEmailConflict):
			return 0, fmt.Errorf("create user: %w", ErrEmailConflict)
		case errors.Is(err, repository.ErrUsernameConflict):
			return 0, fmt.Errorf("create user: %w", ErrUsernameConflict)
		case errors.Is(err, repository.ErrConflict):
			return 0, fmt.Errorf("%w: create user: %w", ErrConflict, err)
		}
		return 0, fmt.Errorf("%w: create user: %w", ErrInternal, err)
	}

	return id, nil
}

// GetByID retrieves a user by ID.
// It returns ErrInvalidInput if id <= 0,
// ErrNotFound if the user does not exist,
// or ErrInternal if retrieval fails.
func (s *UserService) GetByID(ctx context.Context, id int64) (model.User, error) {
	if err := validateID(id); err != nil {
		return model.User{}, fmt.Errorf("get user: %w", err)
	}

	user, err := s.user.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.User{}, fmt.Errorf("%w: user with id %d", ErrNotFound, id)
		}
		return model.User{}, fmt.Errorf("%w: get user with id %d: %w", ErrInternal, id, err)
	}

	return user, nil
}

// GetByEmail retrieves a user by their Email.
// It returns ErrInvalidEmail if Email format is invalid,
// ErrNotFound if the Email does not exist,
// or ErrInternal if retrieval fails.
func (s *UserService) GetByEmail(ctx context.Context, email string) (model.User, error) {
	email, err := validateEmail(email)
	if err != nil {
		return model.User{}, fmt.Errorf("get user: %w", err)
	}

	user, err := s.user.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.User{}, fmt.Errorf("%w: user with email %s", ErrNotFound, email)
		}
		return model.User{}, fmt.Errorf("%w: get user with email %s: %w", ErrInternal, email, err)
	}

	return user, nil
}

// Delete removes a user by id.
// It returns ErrInvalidInput if id is not a positive integer,
// ErrNotFound if the user does not exist,
// or ErrInternal wrapped with the underlying error if deletion fails.
func (s *UserService) Delete(ctx context.Context, id int64) error {
	if err := validateID(id); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	err := s.user.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("%w: user with id %d", ErrNotFound, id)
		}
		return fmt.Errorf("%w: delete user with id %d: %w", ErrInternal, id, err)
	}

	return nil
}
