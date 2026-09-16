package service

import (

	"context"

	"forum/internal/repository"
	"forum/internal/model"
)

type PostService struct {
	repo *repository.PostRepository
}

func NewPostService(repo *repository.PostRepository) *PostService {
	return &PostService{
	repo: repo, 	
	}
}

func(service *PostService) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	newPost, err := service.repo.CreatePost(ctx, req)
	if err != nil {
		return model.Post{}, err
	}

	return newPost, nil
}
