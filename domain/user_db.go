package domain

import (
	
	"github.com/jmoiron/sqlx"
)

type userDbRepo struct {
	db *sqlx.DB
}

/* 
func NewUserDbRepo(db *sqlx.DB) UserRepo {
	return &userDbRepo{
		db: db,
	}
}

*/