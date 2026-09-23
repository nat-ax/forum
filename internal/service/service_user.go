package service

import (
	"forum/internal/repository"
)

type UserService struct {
	user *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo}
}
