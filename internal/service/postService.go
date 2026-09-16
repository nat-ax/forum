package service

import (

	"database/sql"
	"context"
	"errors"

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

func(s *PostService) CreatePost(ctx context.Context, req model.PostReq) (model.Post, error) {

	newPost, err := s.repo.CreatePost(ctx, req)
	if err != nil {
		return model.Post{}, err
	}

	return newPost, nil
}

func(s *PostService) GetPostByID(ctx context.Context, id int) (model.Post, error) {

	post, err := s.repo.GetPostByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Post{}, ErrNotFound
		}
		return model.Post{}, err
	}

	return post, nil
}

func(s *PostService) GetAllPosts(ctx context.Context) ([]model.Post, error) {

	posts, err := s.repo.GetAllPosts(ctx) 
	if err != nil {
		return nil, err
	}
	
	return posts, nil
}

func(s *PostService) PatchPost(ctx context.Context, req model.PostPatchReq, id int) (model.Post, error) {

	post, err := s.repo.PatchPost(ctx, req, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Post{}, ErrNotFound
		}
		return model.Post{}, err
	}

	return post, nil

}

func(s *PostService) DeletePost(ctx context.Context, id int) (string, error) {

	title, err := s.repo.DeletePost(ctx, id) 
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}

	return title, nil
}
