package service

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrInvalidInput     = errors.New("invalid input")
	ErrInvalidCategory  = fmt.Errorf("%w: select valid categories", ErrInvalidInput)
	ErrInvalidEmail     = fmt.Errorf("%w: invalid email", ErrInvalidInput)
	ErrInvalidUsername  = fmt.Errorf("%w: invalid username", ErrInvalidInput)
	ErrInvalidPassword  = fmt.Errorf("%w: invalid password", ErrInvalidInput)
	ErrConflict         = errors.New("conflict")
	ErrEmailConflict    = fmt.Errorf("%w: email is taken", ErrConflict)
	ErrUsernameConflict = fmt.Errorf("%w: username is taken", ErrConflict)
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrInternal         = errors.New("internal error")
)
