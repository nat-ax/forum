package handlers

import "forum/internal/service"

type Handler struct {
	PostService *service.PostService
}

func NewHandler(postService *service.PostService) *Handler {
	return &Handler{
		PostService: postService,
	}
}
