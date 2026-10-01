package service

import (
	"forum/internal/repository"
)

type Service struct {
	Category *CategoryService
	Post     *PostService
}

func NewService(r *repository.Repository) *Service {
	return &Service{
		Category: NewCategoryService(r.Category),
		Post:     NewPostService(r.Post),
	}
}
