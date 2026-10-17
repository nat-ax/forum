package repository

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrConflict         = errors.New("conflict")
	ErrEmailConflict    = fmt.Errorf("%w: email is taken", ErrConflict)
	ErrUsernameConflict = fmt.Errorf("%w: username is taken", ErrConflict)
	ErrDatabase         = errors.New("database error")
	ErrInvalidCategory  = errors.New("invalid category")
)
