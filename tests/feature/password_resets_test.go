package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertFlash("status", "If that email has an account, we've sent it a reset link.")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("email", user.Email)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertGuest()
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertAuthenticatedAs(&user)
}

func TestUnknownEmailsGetTheSameResetMessage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertFlash("status", "If that email has an account, we've sent it a reset link.")

	if sent := emails.Queued[auth.ResetPasswordEmail](); len(sent) != 0 {
		t.Fatalf("queued %d reset emails for an unknown address, want 0", len(sent))
	}
}

func TestAnInvalidResetTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/reset-password", url.Values{
		"token":                 {"not-a-real-token"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("email")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}
