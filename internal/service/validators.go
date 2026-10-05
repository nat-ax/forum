package service

import (
	"fmt"
	"net/mail"
	"strings"
)

// validateID checks the given id validity.
// It returns ErrInvalidInput if id is not a positive integer.
func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be a positive integer, got %d", ErrInvalidInput, id)
	}

	return nil
}

// validateUsername checks the given id validity.
// It returns trimmed username
// or ErrInvalidInput if username is invalid.
func validateUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return "", fmt.Errorf("%w: cannot be empty", ErrInvalidUsername)
	}
	if len(username) > 36 {
		return "", fmt.Errorf("%w: cannot exceed 36 characters", ErrInvalidUsername)
	}

	return username, nil
}

// validateEmail checks the given id validity.
// It returns trimmed email
// or ErrInvalidInput if email is invalid.
func validateEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return "", fmt.Errorf("%w: cannot be empty", ErrInvalidEmail)
	}
	if len(email) > 254 {
		return "", fmt.Errorf("%w: cannot exceed 254 characters", ErrInvalidEmail)
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", fmt.Errorf("%w: format is invalid", ErrInvalidEmail)
	}

	return email, nil
}
