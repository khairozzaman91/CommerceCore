package domain

import "time"

type User struct {
    ID            uint      `json:"id" db:"id"`
    FirstName     string    `json:"first_name" db:"first_name"`
    LastName      string    `json:"last_name" db:"last_name"`
    Email         string    `json:"email" db:"email"`
    Password      string    `json:"-" db:"password"`
    Phone         string    `json:"phone" db:"phone"`
    IsShopOwner   bool      `json:"is_shop_owner" db:"is_shop_owner"`
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
    UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}
