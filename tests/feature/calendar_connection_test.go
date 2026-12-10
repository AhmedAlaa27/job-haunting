package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/queuetest"

	"app/calendarsync"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func calendarProfile(scopes ...string) *social.Profile {
	return &social.Profile{
		ID: "google-123", Email: "owner@gmail.example", EmailVerified: true,
		Token: social.Token{Access: "access-1", Refresh: "refresh-1", ExpiresAt: time.Now().Add(time.Hour), Scopes: scopes},
	}
}

func TestConnectingGoogleCalendar(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client).Respond(calendarsURL, httpclienttest.JSON(map[string]string{"id": "cal-1"}))
	jobs := queuetest.New(client)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	upcoming := addReminder(t, client, application, models.SyncLocalOnly, nil)
	// A real password login, so the session holds the user (ActingAs bypasses the session).
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
	fake := client.FakeSocial(social.Google, calendarProfile("openid", services.CalendarScope))

	fake.Get("/settings/calendar/connect").AssertRedirect("https://social.fake/google/authorize")
	fake.Get("/auth/google/callback").
		AssertRedirect("/settings").
		AssertFlash("status", "Google Calendar connected. Your upcoming reminders are being added to the \"Job Hunt\" calendar.").
		// Calendar access never logs anyone in or out: it's the same user.
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("google_connections", db.Values{"user_id": user.ID, "google_email": "owner@gmail.example", "calendar_id": "cal-1"})
	if created := sent(google, http.MethodPost, "/calendar/v3/calendars"); len(created) != 1 || created[0].Data()["summary"] != "Job Hunt" {
		t.Errorf("want one \"Job Hunt\" calendar created, got %v", created)
	}
	client.AssertDatabaseHas("reminders", db.Values{"id": upcoming.ID, "sync_status": "pending"})
	jobs.AssertPushed(func(j queuetest.Job[calendarsync.SyncReminder]) bool { return j.Job.ReminderID == upcoming.ID })
	// Google sign-in wasn't touched.
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider_id": nil})
}

func TestConnectingWithoutTheCalendarPermissionIsRefused(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client)
	user := client.Create(factories.User)
	fake := client.ActingAs(&user).FakeSocial(social.Google, calendarProfile("openid")) // box unticked

	fake.Get("/settings/calendar/connect")
	fake.Get("/auth/google/callback").
		AssertRedirect("/settings").
		AssertFlash("status", "Google Calendar wasn't connected: tick the calendar permission on Google's screen.")

	client.AssertDatabaseEmpty("google_connections")
	google.AssertNothingSent()
}

func TestCancellingTheCalendarConnectReturnsToSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	fake := client.ActingAs(&user).FakeSocialDenied(social.Google)

	fake.Get("/settings/calendar/connect")
	fake.Get("/auth/google/callback").AssertRedirect("/settings").AssertFlash("status", "Google Calendar wasn't connected.")
}

func TestASignedInUserLandingOnTheSignInCallbackGoesToTheBoard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).FakeSocial(social.Google, calendarProfile()).Get("/auth/google/callback").AssertRedirect("/")
}

func TestDisconnectingGoogleCalendar(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client).Respond("oauth2.googleapis.com/revoke", httpclienttest.Status(http.StatusOK))
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncSynced, new("evt-1"))

	client.ActingAs(&user).Delete("/settings/calendar").AssertRedirect("/settings")

	client.AssertDatabaseEmpty("google_connections")
	client.AssertDatabaseHas("reminders", db.Values{"id": reminder.ID, "sync_status": "local_only", "google_event_id": nil})
	google.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.Data()["token"] == "refresh-1"
	})
}

func TestTheSettingsPageShowsTheConnection(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)

	as.Get("/settings").AssertInertia("Settings").AssertProp("calendar", nil)

	connectCalendar(t, client, user, new("cal-1"))
	as.Get("/settings").
		AssertProp("calendar.google_email", "owner@gmail.example").
		AssertProp("calendar.ready", true).
		AssertPropMissing("calendar.token")
}

func TestUsersCanChangeTheirTimezone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)

	as.Put("/settings", url.Values{"timezone": {"Mars/Olympus_Mons"}}).AssertInvalid("timezone")
	as.Put("/settings", url.Values{"timezone": {"Local"}}).AssertInvalid("timezone")
	as.Put("/settings", url.Values{"timezone": {"Europe/Berlin"}}).AssertRedirect("/settings")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "timezone": "Europe/Berlin"})
}

// The download itself runs VACUUM INTO, which SQLite refuses inside the transaction
// every test runs in, so it's checked against a real file database instead (M9).
func TestGuestsCannotDownloadABackup(t *testing.T) {
	client := tests.New(t)

	client.Get("/settings/backup").AssertRedirect("/login")
}
