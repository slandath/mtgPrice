package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
)

type User struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Email           string           `json:"email"`
	EmailVerifiedAt *time.Time       `json:"email_verified_at"`
	Password        *string          `json:"-"`
	RememberToken   *string          `json:"-"`
	Image           *string          `json:"image"`
	Role            string           `json:"role" db:",default"`
	Banned          bool             `json:"banned" db:",default"`
	BanReason       *string          `json:"ban_reason"`
	BanExpires      *time.Time       `json:"ban_expires"`
	Provider        *social.Provider `json:"provider"`
	ProviderID      *string          `json:"-"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

func (u *User) BanActive(now time.Time) bool {
	if !u.Banned {
		return false
	}
	return u.BanExpires == nil || u.BanExpires.After(now)
}
