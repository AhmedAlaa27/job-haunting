// Package calendarconnections connects Google Calendar (Create, then Finish from the
// Google callback) and disconnects it (Destroy). Calendar access is separate from
// sign-in: none of this ever logs anyone in or changes users (DESIGN.md §9.4).
package calendarconnections

import (
	"errors"
	"log/slog"
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/calendarsync"
	"app/models"
	"app/services"
)

// Intent is the session's oauth_intent value that sends the Google callback here.
const Intent = "calendar"

// Create sends the user to Google to grant calendar access. access_type=offline
// and prompt=consent make Google return a refresh token (DESIGN.md §19 V6).
func Create(r *web.Request) *web.Response {
	r.Session().Put("oauth_intent", Intent)

	return social.RedirectWith(r, social.Google, social.Options{
		Scopes: []string{services.CalendarScope},
		Params: url.Values{"access_type": {"offline"}, "prompt": {"consent"}},
	})
}

// Finish completes a connect when Google redirects back to /auth/google/callback.
func Finish(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Google)
	if errors.Is(err, social.ErrDenied) {
		inertia.Flash(r, "status", "Google Calendar wasn't connected.")

		return web.RedirectRoute("settings.show")
	}
	if err != nil {
		return web.Fail(err)
	}

	err = calendarsync.Connect(r, models.CurrentUser(r), profile)
	switch {
	case errors.Is(err, calendarsync.ErrScopeNotGranted):
		inertia.Flash(r, "status", "Google Calendar wasn't connected: tick the calendar permission on Google's screen.")
	case errors.Is(err, calendarsync.ErrNoRefreshToken):
		inertia.Flash(r, "status", "Google didn't grant lasting access. Please connect again.")
	case err != nil:
		slog.ErrorContext(r, "connecting Google Calendar failed", "error", err)
		inertia.Flash(r, "status", "Connecting Google Calendar failed. Please try again later.")
	default:
		inertia.Flash(r, "status", "Google Calendar connected. Your upcoming reminders are being added to the \"Job Hunt\" calendar.")
	}

	return web.RedirectRoute("settings.show")
}

func Destroy(r *web.Request) *web.Response {
	if err := calendarsync.Disconnect(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Google Calendar disconnected. Reminders now stay in the app only.")

	return web.RedirectRoute("settings.show")
}
