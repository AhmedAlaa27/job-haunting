package models

import (
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
)

// GoogleConnection is a user's Google Calendar access (DESIGN.md §9.4). It is
// separate from Google sign-in: disconnecting it never affects logging in.
type GoogleConnection struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	GoogleEmail string `json:"google_email"`
	// Token holds the access and refresh tokens, encrypted at rest with APP_KEY.
	Token       *crypt.Encrypted[social.Token] `json:"-"`
	CalendarID  *string                        `json:"calendar_id"`
	Scopes      string                         `json:"scopes"`
	ConnectedAt time.Time                      `json:"connected_at"`
	CreatedAt   time.Time                      `json:"created_at"`
	UpdatedAt   time.Time                      `json:"updated_at"`
}
