package service

import (
	"forum/internal/repository"

	authService "github.com/markusnieminen1/goauth/service"
)

type Service struct {
	User     *UserService
	Category *CategoryService
	Post     *PostService
	Comment  *CommentService
	Vote     *VoteService
	Favorite *FavoriteService
}

func NewService(r *repository.Repository, accountRepo authService.AccountService) *Service {
	return &Service{
		User:     NewUserService(r.User, accountRepo),
		Category: NewCategoryService(r.Category),
		Post:     NewPostService(r.Post),
		Comment:  NewCommentService(r.Comment),
		Vote:     NewVoteService(r.Vote, r.User),
		Favorite: NewFavoriteService(r.Favorite, r.User, r.Post),
	}
}
