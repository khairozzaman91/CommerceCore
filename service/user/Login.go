package service

import (
	"Ecommerce/dto"
	"Ecommerce/utils"
	"fmt"
)

func (s *userService) Login(req *dto.LoginRequest) (*dto.UserResponse, string, error) {
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, "", err
	}

	// Password Check with Hash
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, "", fmt.Errorf("invalid email or password")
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
