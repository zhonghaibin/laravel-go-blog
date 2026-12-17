package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	MessagePrivacy  string     `json:"-" db:",default"`
	PrivacyVersion  int64      `json:"-" db:",default"`
	Bio             string     `json:"bio" db:",default"`
	AvatarURL       string     `json:"avatar_url" db:",default"`
	Website         string     `json:"website" db:",default"`
	ProfileVersion  int64      `json:"profile_version" db:",default"`
	AdminVersion    int64      `json:"admin_version" db:",default"`
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	IsAdmin         bool       `json:"is_admin" db:",default"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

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

func ManageSite() auth.Ability[User] {
	return func(ctx context.Context, user *User) error { return auth.Allow(CanAccessAdmin(ctx, user)) }
}

func (u User) HasVerifiedEmail() bool { return u.EmailVerifiedAt != nil }

func (u User) EmailForVerification() string { return u.Email }

func (u User) MailAddress() mail.Address { return mail.Address{Name: u.Name, Email: u.Email} }
