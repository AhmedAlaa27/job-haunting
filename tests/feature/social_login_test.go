package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func googleProfile(email string) *social.Profile {
	return &social.Profile{ID: "google-123", Name: "Job Hunter", Email: email, EmailVerified: true}
}

func TestTheGoogleRedirectSendsUsersToGoogle(t *testing.T) {
	client := tests.New(t)

	client.FakeSocial(social.Google, googleProfile("owner@example.com")).
		Get("/auth/google/redirect").
		AssertRedirect("https://social.fake/google/authorize")
}

func TestTheFirstUserCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)

	client.FakeSocial(social.Google, googleProfile("Owner@Example.com")).
		Get("/auth/google/callback").
		AssertRedirect("/")

	client.Get("/").AssertOK().AssertInertia("Dashboard")
	client.AssertDatabaseHas("users", db.Values{
		"email":       "owner@example.com",
		"provider":    "google",
		"provider_id": "google-123",
		"password":    nil,
	})
}

func TestGoogleSignInLinksAVerifiedUserAndKeepsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.FakeSocial(social.Google, googleProfile(user.Email)).
		Get("/auth/google/callback").
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider_id": "google-123"})

	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)
}

func TestALinkedUserIsFoundByGoogleIDAfterChangingEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.FakeSocial(social.Google, googleProfile(user.Email)).Get("/auth/google/callback")
	client.Post("/logout", nil)

	client.FakeSocial(social.Google, googleProfile("new-address@example.com")).
		Get("/auth/google/callback").
		AssertAuthenticatedAs(&user)
}

func TestGoogleSignInRefusesToLinkAnUnverifiedUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.FakeSocial(social.Google, googleProfile(user.Email)).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertFlash("status", "Log in with your password and verify your email before using Google sign-in.").
		AssertGuest()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider_id": nil})
}

func TestGoogleSignInRefusesAnUnverifiedGoogleEmail(t *testing.T) {
	client := tests.New(t)
	profile := googleProfile("owner@example.com")
	profile.EmailVerified = false

	client.FakeSocial(social.Google, profile).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()
	client.AssertDatabaseEmpty("users")
}

func TestGoogleSignUpIsClosedAfterTheFirstUser(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	client.FakeSocial(social.Google, googleProfile("stranger@example.com")).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()
	client.AssertDatabaseCount("users", 1)
}

func TestCancellingGoogleSignInReturnsToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.Google).Get("/auth/google/callback").AssertRedirect("/login")
}

func TestAGoogleOnlyAccountCannotLogInWithAPassword(t *testing.T) {
	client := tests.New(t)
	client.FakeSocial(social.Google, googleProfile("owner@example.com")).Get("/auth/google/callback")
	client.Post("/logout", nil)

	client.Post("/login", url.Values{"email": {"owner@example.com"}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}
