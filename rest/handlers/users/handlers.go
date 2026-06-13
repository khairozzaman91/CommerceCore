package user

import (
	"Ecommerce/config"
	repoUser "Ecommerce/repo"
)

type Handler struct {
	cnf config.Config
	userRepo repoUser.UserRepo
}

func NewHandler(cnf config.Config ,user repoUser.UserRepo) *Handler {

	return &Handler{
		userRepo: user,
        cnf: cnf,
	}

}
