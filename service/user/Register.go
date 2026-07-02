package service

import (
	domain "Ecommerce/domain/user"
	"Ecommerce/dto"
	"Ecommerce/utils"
)

func (s *userService) Register(req *dto.CreateUserRequest) (*dto.UserResponse, string, error) {
	// Password Hashing
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, "", err
	}

	user := &domain.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		Password:    hashedPassword, // hashed password
		Phone:       req.Phone,
		IsShopOwner: req.IsShopOwner,
	}

	err = s.repo.Create(user)
	if err != nil {
		return nil, "", err
	}

	response := &dto.UserResponse{
		ID:          user.ID,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		Phone:       user.Phone,
		IsShopOwner: user.IsShopOwner,
	}

	token, err := utils.CreateJwt(s.secretKey, utils.Payload{
		Sub:         user.ID,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		IsShopOwner: user.IsShopOwner,
	})

	if err != nil {
		return response, "", err
	}

	return response, token, nil
}
