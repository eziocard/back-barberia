package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID             int64     `json:"id"`
	FirstName      string    `json:"first_name"`
	SecondName     *string   `json:"second_name"`
	FirstLastName  string    `json:"first_last_name"`
	SecondLastName *string   `json:"second_last_name"`
	Contact        string    `json:"contact"`
	IsActive       bool      `json:"is_active"`
	IsAdmin        bool      `json:"is_admin"`
	Username       string    `json:"username"`
	Password       string    `json:"-"`
	RememberToken  *string   `json:"-"`
	APIToken       *string   `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func ManageServiceCatalog() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsActive && user.IsAdmin)
	}
}
