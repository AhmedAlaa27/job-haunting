package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/calendarconnections"
	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Google)
}

// Callback receives every Google sign-in and calendar connect: Google allows one
// callback URL here, so a session flag set before leaving says which this is
// (DESIGN.md §9.4).
func Callback(r *web.Request) *web.Response {
	intent, _ := r.Session().Pull[string]("oauth_intent")
	if intent == calendarconnections.Intent && models.CurrentUser(r) != nil {
		return calendarconnections.Finish(r)
	}

	// The route is no longer guests-only, so a signed-in user who lands here is done.
	if models.CurrentUser(r) != nil {
		return web.RedirectRoute("dashboard")
	}

	profile, err := social.User(r, social.Google)
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, refusal, err := findOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if refusal != "" {
		inertia.Flash(r, "status", refusal)

		return web.RedirectRoute("login")
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// findOrCreateUser follows DESIGN.md §6.3. Unlike the framework docs' example, it
// never clears a password: it refuses to link an unverified account instead.
// It returns either a user to log in or a message explaining why it won't.
func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, string, error) {
	// Look up by Google's account ID first: it stays the same when the email changes.
	linked, err := model.Query[models.User]().
		Where("provider", "=", profile.Provider).
		Where("provider_id", "=", profile.ID).
		First(ctx)
	if err == nil {
		return &linked, "", nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, "", err
	}

	// Only an address Google confirmed may be matched to an account.
	// Emails are stored lowercased (see the login and sign-up forms).
	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, "We couldn't confirm your Google email address.", nil
	}

	user, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return createUser(ctx, profile, email)
	}
	if err != nil {
		return nil, "", err
	}

	if user.EmailVerifiedAt == nil {
		return nil, "Log in with your password and verify your email before using Google sign-in.", nil
	}

	values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
	if err := model.Update(ctx, &user, values); err != nil {
		return nil, "", err
	}

	return &user, "", nil
}

func createUser(ctx context.Context, profile *social.Profile, email string) (*models.User, string, error) {
	open, err := models.CanRegister(ctx)
	if err != nil {
		return nil, "", err
	}
	if !open {
		return nil, "Registration is closed. Log in with the account you already have.", nil
	}

	now := date.Now(ctx)
	user := models.User{
		Name:            cmp.Or(profile.Name, email),
		Email:           email,
		EmailVerifiedAt: &now,
		Provider:        &profile.Provider,
		ProviderID:      &profile.ID,
	}
	if err := model.Create(ctx, &user); err != nil {
		return nil, "", err
	}

	return &user, "", nil
}
