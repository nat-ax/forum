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
		return "", fmt.Errorf("%w: empty username", ErrInvalidInput)
	}
	if len(username) > 36 {
		return "", fmt.Errorf("%w: username is too long", ErrInvalidInput)
	}

	return username, nil
}

// validateEmail checks the given id validity.
// It returns trimmed email
// or ErrInvalidInput if email is invalid.
func validateEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return "", fmt.Errorf("%w: empty email", ErrInvalidInput)
	}
	if len(email) > 254 {
		return "", fmt.Errorf("%w: email is too long", ErrInvalidInput)
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", fmt.Errorf("%w: invalid email address", ErrInvalidInput)
	}

	return email, nil
}
