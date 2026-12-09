package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	// Password is a pointer because a Google-only account has none: nil maps to SQL NULL.
	Password      *string          `json:"-"`
	RememberToken *string          `json:"-"`
	Provider      *social.Provider `json:"provider"`
	ProviderID    *string          `json:"-"`
	Timezone      string           `json:"timezone" db:",default"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// MailAddress makes User a mail recipient, for verification and password reset emails.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// Location is the user's timezone, for showing times and for deciding what "today" is.
// An unknown name falls back to UTC rather than failing the request.
func (u User) Location() *time.Location {
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		return time.UTC
	}

	return loc
}

// CanRegister reports whether sign-up is still open: this is a single-user app,
// so registration closes once the first account exists.
func CanRegister(ctx context.Context) (bool, error) {
	exists, err := model.Query[User]().Exists(ctx)

	return !exists, err
}
