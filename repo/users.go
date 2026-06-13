package repo

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type User struct {
	ID          int    `json:"id" db:"id"`
	FirstName   string `json:"first_name" db:"first_name"`
	LastName    string `json:"last_name" db:"last_name"`
	Email       string `json:"email" db:"email"`
	Password    string `json:"password" db:"password"`
	IsShopOwner bool   `json:"is_shop_owner" db:"is_shop_owner"`
}

type UserRepo interface {
	Create(u User) (*User, error)
	Find(email, pass string) (*User, error)
	List() ([]*User, error)
	Delete(usrId int) error
	Update(u User) (*User, error)
}

type userRepo struct {
	dbCon *sqlx.DB
}

func NewUserRepo(dbCon *sqlx.DB) UserRepo {
	return &userRepo{
		dbCon: dbCon,
	}
}

func (r *userRepo) Create(user User) (*User, error) {
	query := `
        INSERT INTO users (
            first_name, 
            last_name,
            email, 
            password,
            is_shop_owner
        )
        VALUES (
            :first_name, 
            :last_name, 
            :email, 
            :password, 
            :is_shop_owner
        )
        RETURNING id`

	rows, err := r.dbCon.NamedQuery(query, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userID int
	if rows.Next() {
		err = rows.Scan(&userID)
		if err != nil {
			return nil, err
		}
	}

	user.ID = userID
	return &user, nil
}

func (r *userRepo) Find(email, pass string) (*User, error) {
	query := `
	        SELECT id,
			first_name, 
			last_name, 
			email, 
			password, 
			is_shop_owner 
	        FROM users WHERE email = $1 AND password = $2`

	var user User
	err := r.dbCon.Get(&user, query, email, pass)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	return &user, nil
}

func (r *userRepo) List() ([]*User, error) {

	query := `
			SELECT id, 
			first_name, 
			last_name, email, 
			password, 
			is_shop_owner 
			FROM 
			users`

	var users []*User
	err := r.dbCon.Select(&users, query)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *userRepo) Delete(usrId int) error {

	query := `
	DELETE FROM users 
	WHERE id = $1`

	result, err := r.dbCon.Exec(query, usrId)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user with id %d not found", usrId)
	}

	return nil
}

func (r *userRepo) Update(u User) (*User, error) {

	query := `
        UPDATE users 
        SET 
		first_name = :first_name, 
        last_name = :last_name, 
        email = :email, 
        password = :password, 
        is_shop_owner = :is_shop_owner
        WHERE id = :id`

	result, err := r.dbCon.NamedExec(query, u)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("user with id %d not found", u.ID)
	}

	return &u, nil
}