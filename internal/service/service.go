package service

import (
	"forum/internal/repository"
)

type Service struct {
	User     *UserService
	Category *CategoryService
	Post     *PostService
	Comment  *CommentService
	Vote     *VoteService
	Favorite *FavoriteService
}

func NewService(r *repository.Repository) *Service {
	return &Service{
		User:     NewUserService(r.User),
		Category: NewCategoryService(r.Category),
		Post:     NewPostService(r.Post),
		Comment:  NewCommentService(r.Comment),
		Vote:     NewVoteService(r.Vote, r.User),
		Favorite: NewFavoriteService(r.Favorite, r.User, r.Post),
	}
}
