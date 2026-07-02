package service

import (
	"Ecommerce/config"
	"Ecommerce/dto"
	repository "Ecommerce/repository/user"
)

type UserService interface {
	Register(req *dto.CreateUserRequest) (*dto.UserResponse, string, error)
	Login(req *dto.LoginRequest) (*dto.UserResponse, string, error)
	GetByID(id uint) (*dto.UserResponse, error)
}

type userService struct {
	repo      repository.UserRepository
	secretKey string
}

func NewUserService(repo repository.UserRepository, cnf *config.Config) UserService {
	return &userService{
		repo:      repo,
		secretKey: cnf.JwtSecertKey,
	}
}
