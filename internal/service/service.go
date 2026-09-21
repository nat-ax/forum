package service

import (
	"forum/internal/repository"
)

type Service struct {
	Category *CategoryService
}

func NewService(r *repository.Repository) *Service {
	return &Service{
		Category: NewCategoryService(r.Category),
	}
}
