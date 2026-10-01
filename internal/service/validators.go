package service

import "fmt"

// validateID checks the given id validity.
// It returns ErrInvalidInput if id is not a positive integer.
func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be a positive integer, got %d", ErrInvalidInput, id)
	}

	return nil
}
