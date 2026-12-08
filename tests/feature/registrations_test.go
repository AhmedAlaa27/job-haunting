package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheFirstUserCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Get("/register").AssertOK().AssertInertia("Auth/Register")

	client.Post("/register", url.Values{
		"name":                  {"Ahmed"},
		"email":                 {"Owner@Example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertRedirect("/email/verify").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "Ahmed", "email": "owner@example.com", "email_verified_at": nil})

	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
}

func TestRegistrationRequiresAConfirmedPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ahmed"},
		"email":                 {"owner@example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"different"},
	}).AssertInvalid("password").AssertGuest()

	client.AssertDatabaseEmpty("users")
}

func TestRegistrationClosesAfterTheFirstUser(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	client.Get("/login").AssertProp("canRegister", false)
	client.Get("/register").AssertNotFound()
	client.Post("/register", url.Values{
		"name":                  {"Intruder"},
		"email":                 {"intruder@example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertNotFound()

	client.AssertDatabaseCount("users", 1)
}
