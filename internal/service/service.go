package service

import (
	"forum/internal/repository"
)

type Service struct {
	User     *UserService
	Category *CategoryService
	Post     *PostService
}

func NewService(r *repository.Repository) *Service {
	return &Service{
		User:     NewUserService(r.User),
		Category: NewCategoryService(r.Category),
		Post:     NewPostService(r.Post),
	}
}
