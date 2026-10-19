package service

import (
	"context"
	"errors"
	"fmt"
	"forum/internal/model"
	"forum/internal/repository"

	"github.com/markusnieminen1/goauth/domain/customerrors"
	authmodels "github.com/markusnieminen1/goauth/domain/sharedmodels"
	authService "github.com/markusnieminen1/goauth/service"
	authUser "github.com/markusnieminen1/goauth/store/user"
)

type UserService struct {
	user    *repository.UserRepository
	account authService.AccountService
}

func NewUserService(userRepo *repository.UserRepository, accountRepo authService.AccountService) *UserService {
	return &UserService{userRepo, accountRepo}
}

// Create creates a new unique user through the auth service.
// It returns ErrInvalidEmail, ErrInvalidUsername or ErrInvalidPassword if the input
// fails validation, ErrEmailConflict or ErrUsernameConflict if already taken,
// or ErrInternal if creation fails.
func (s *UserService) Create(ctx context.Context, input model.CreateUser) (authmodels.AuthCookies, error) {

	authCookies, err := s.account.Register(ctx,
		authmodels.RegisterInput{Email: input.Email, Username: input.Username, Password: input.Password})

	if err != nil {

		switch {

		case errorIsAny(err, customerrors.ErrEmailEmpty, customerrors.ErrEmailTooLong, customerrors.ErrEmailInvalid):
			return authmodels.AuthCookies{}, fmt.Errorf("create user: %w", ErrInvalidEmail)

		case errorIsAny(err, customerrors.ErrUsernameEmpty, customerrors.ErrUsernameTooShort,
			customerrors.ErrUsernameTooLong, customerrors.ErrUsernameInvalidChar, customerrors.ErrUsernameForbiddenChar, customerrors.ErrUsernameNoLetters):
			return authmodels.AuthCookies{}, fmt.Errorf("create user: %w", ErrInvalidUsername)

		case errorIsAny(err, customerrors.ErrPasswordEmpty, customerrors.ErrPasswordTooShort, customerrors.ErrPasswordTooLong,
			customerrors.ErrPasswordNeedsUpper, customerrors.ErrPasswordNeedsLower, customerrors.ErrPasswordNeedsDigit,
			customerrors.ErrPasswordNeedsSymbol, customerrors.ErrPasswordForbiddenChar):
			return authmodels.AuthCookies{}, fmt.Errorf("create user: %w", ErrInvalidPassword)

		case errors.Is(err, authUser.ErrEmailTaken):
			return authmodels.AuthCookies{}, fmt.Errorf("create user: %w", ErrEmailConflict)

		case errors.Is(err, authUser.ErrUsernameTaken):
			return authmodels.AuthCookies{}, fmt.Errorf("create user: %w", ErrUsernameConflict)
		}

		return authmodels.AuthCookies{}, fmt.Errorf("%w: create user: %w", ErrInternal, err)
	}

	return authCookies, nil
}

func errorIsAny(err error, targetErrors ...error) bool {

	for _, target := range targetErrors {

		if errors.Is(err, target) {
			return true
		}
	}

	return false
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
