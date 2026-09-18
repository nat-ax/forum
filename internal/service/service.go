package service

import (
	"errors"
	"forum/internal/repository"
)

var (
	ErrBadRequest   = errors.New("bad request")
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

type Service struct {
	Category *CategoryService
}

func NewService(r *repository.Repository) *Service {
	return &Service{
		Category: NewCategoryService(r.Category),
	}
}
