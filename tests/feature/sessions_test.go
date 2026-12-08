package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertProp("canRegister", true)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user).
		AssertCookieMissing("remember_web")

	client.Get("/").AssertOK().AssertInertia("Dashboard")
}

func TestLoginEmailIsCaseInsensitive(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {strings.ToUpper(user.Email)}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)
}

func TestRememberMeSetsTheRememberCookie(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"1"}}).
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).AssertGuest()
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts. Please try again later.").
		AssertGuest()
}

func TestASuccessfulLoginClearsFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 4 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}})
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
	client.Post("/logout", nil).AssertGuest()

	for range 4 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}})
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestLoggedInUsersSkipTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/").AssertRedirect("/login")
}
