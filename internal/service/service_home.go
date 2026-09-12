package service

import (
	"forum/internal/model"
)

type HomeData struct {
	Categories []model.Category
}

func (s *Service) GetHomeData() (*HomeData, error) {
	categories, err := s.repo.GetAllCategories()
	if err != nil {
		return nil, err
	}

	return &HomeData{categories}, nil
}
