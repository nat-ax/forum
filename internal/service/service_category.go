package service

import (
	"context"
	"errors"
	"fmt"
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
// It returns ErrInternal wrapped with the underlying error if get categories fails.
func (s *CategoryService) GetAll(ctx context.Context) ([]model.Category, error) {
	categories, err := s.category.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: get all categories: %w", ErrInternal, err)
	}

	return categories, nil
}

// GetByID returns a category by its ID.
// It returns ErrInvalidInput if the id is not a positive integer,
// ErrNotFound if no category with the specified ID exists,
// or ErrInternal wrapped with the underlying error if get category fails.
func (s *CategoryService) GetByID(ctx context.Context, id int64) (model.Category, error) {
	if err := validateID(id); err != nil {
		return model.Category{}, fmt.Errorf("get category: %w", err)
	}

	category, err := s.category.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Category{}, fmt.Errorf("%w: category with id %d", ErrNotFound, id)
		}
		return model.Category{}, fmt.Errorf("%w: get category by id %d: %w", ErrInternal, id, err)
	}

	return category, nil
}
