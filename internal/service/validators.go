package service

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

// validateID checks the given id validity.
// It returns ErrInvalidInput if id is not a positive integer.
func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be a positive integer, got %d", ErrInvalidInput, id)
	}

	return nil
}

// validateUsername returns trimmed username
// or ErrInvalidUsername if username is not 1-36 characters long.
func validateUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return "", fmt.Errorf("%w: cannot be empty", ErrInvalidUsername)
	}
	if utf8.RuneCountInString(username) > 36 {
		return "", fmt.Errorf("%w: cannot exceed 36 characters", ErrInvalidUsername)
	}

	return username, nil
}

// validateEmail returns trimmed email
// or ErrInvalidEmail if email exceeds 254 characters or its format is invalid.
func validateEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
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
