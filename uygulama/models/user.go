package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	Email              string     `json:"email"`
	Phone              *string    `json:"-"`
	GitHubURL          *string    `json:"-" db:"github_url"`
	Bio                *string    `json:"-"`
	ArchiveNameConsent bool       `json:"-" db:",default"`
	EmailVerifiedAt    *time.Time `json:"email_verified_at"`
	Password           string     `json:"-"`
	RememberToken      *string    `json:"-"`
	IsActive           bool       `json:"is_active"`
	IsSystemAdmin      bool       `json:"is_system_admin"`
	ActivatedAt        *time.Time `json:"activated_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	// Bu uygulama kalıcı giriş çerezi vermiyor, eski çerezleri de kabul etmez.
	return ""
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

type ActiveUsers struct {
	auth.ModelUsers[User]
}

func (ActiveUsers) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Where("id", "=", id).Where("is_active", "=", true).First(ctx)
	return auth.Found(&user, err)
}

func (ActiveUsers) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().Where("email", "=", email).Where("is_active", "=", true).First(ctx)
	return auth.Found(&user, err)
}

func SystemAdmin(_ context.Context, user *User) error {
	return auth.Allow(user.IsActive && user.IsSystemAdmin)
}
