package service

import (
	"context"
	"forum/internal/model"
	"forum/internal/repository"
)

type CategoryService struct {
	category *repository.CategoryRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo}
}

// GetAll returns all categories with ID and Name.
func (s *CategoryService) GetAll(ctx context.Context) ([]model.Category, error) {
	categories, err := s.category.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return categories, nil
}

// GetByID returns a category by its ID.
func (s *CategoryService) GetByID(ctx context.Context, id int64) (model.Category, error) {
	return s.category.GetByID(ctx, id)
}
