package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/calendarsync"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// eventsURL matches event requests. It must be listed before calendarsURL, which
// would match them too: the fake answers with the first pattern that matches.
const (
	eventsURL    = "googleapis.com/calendar/v3/calendars/*/events*"
	calendarsURL = "googleapis.com/calendar/v3/calendars*"
	tokenURL     = "oauth2.googleapis.com/token"
)

func sent(fake *httpclienttest.Fake, method, urlPart string) []*httpclienttest.Request {
	var matched []*httpclienttest.Request
	for _, req := range fake.Sent() {
		if req.Method == method && strings.Contains(req.URL, urlPart) {
			matched = append(matched, req)
		}
	}

	return matched
}

func TestSyncingCreatesTheCalendarThenTheEvent(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client).
		Respond(eventsURL, httpclienttest.JSON(map[string]string{"id": "evt-1"})).
		Respond(calendarsURL, httpclienttest.JSON(map[string]string{"id": "cal-1"}))
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	conn := connectCalendar(t, client, user, nil)
	reminder := addReminder(t, client, application, models.SyncPending, nil)

	client.Attempt(calendarsync.SyncReminder{ReminderID: reminder.ID}).AssertSucceeded()

	client.AssertDatabaseHas("google_connections", db.Values{"id": conn.ID, "calendar_id": "cal-1"})
	client.AssertDatabaseHas("reminders", db.Values{"id": reminder.ID, "sync_status": "synced", "google_event_id": "evt-1", "last_error": nil})

	created := sent(google, http.MethodPost, "/calendars/cal-1/events")
	if len(created) != 1 || !created[0].HasHeader("Authorization", "Bearer access-1") {
		t.Fatalf("event requests = %v, want one with the user's token", created)
	}
	body := created[0].Data()
	if body["summary"] != "Interview" || body["start"].(map[string]any)["timeZone"] != "Africa/Cairo" {
		t.Errorf("event body = %v", body)
	}
	override := body["reminders"].(map[string]any)["overrides"].([]any)[0].(map[string]any)
	if override["method"] != "popup" || override["minutes"] != float64(30) {
		t.Errorf("reminder override = %v, want a popup 30 minutes before", override)
	}
	if desc, _ := body["description"].(string); !strings.Contains(desc, "/applications/"+id(application.ID)) {
		t.Errorf("description %q doesn't link back to the application", desc)
	}
}

func TestSyncingRefreshesAnExpiredToken(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client).
		Respond(tokenURL, httpclienttest.JSON(map[string]any{"access_token": "access-2", "expires_in": 3600})).
		Respond(eventsURL, httpclienttest.JSON(map[string]string{"id": "evt-1"}))
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	conn := connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncPending, nil)
	client.Travel(2 * time.Hour) // the one-hour token has expired

	client.Attempt(calendarsync.SyncReminder{ReminderID: reminder.ID}).AssertSucceeded()

	if created := sent(google, http.MethodPost, "/events"); len(created) != 1 || !created[0].HasHeader("Authorization", "Bearer access-2") {
		t.Fatalf("the event wasn't created with the refreshed token")
	}
	saved, err := model.Query[models.GoogleConnection]().Find(client.Context(), conn.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Token.Value.Access != "access-2" || saved.Token.Value.Refresh != "refresh-1" {
		t.Errorf("saved token = access %q refresh %q, want the new access token and the same refresh token",
			saved.Token.Value.Access, saved.Token.Value.Refresh)
	}
}

func TestSyncingRecreatesAnEventDeletedInGoogle(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond(eventsURL, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		if req.Method == http.MethodPatch {
			return httpclienttest.Status(http.StatusGone)
		}
		return httpclienttest.JSON(map[string]string{"id": "evt-2"})
	}))
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncPending, new("evt-1"))

	client.Attempt(calendarsync.SyncReminder{ReminderID: reminder.ID}).AssertSucceeded()

	client.AssertDatabaseHas("reminders", db.Values{"id": reminder.ID, "sync_status": "synced", "google_event_id": "evt-2"})
}

func TestASyncFailureIsShownAndRetried(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond(eventsURL, httpclienttest.Status(http.StatusServiceUnavailable))
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncPending, nil)

	// The attempt fails; the worker retries it per SyncReminder.JobOptions (5 tries, with backoff).
	client.Attempt(calendarsync.SyncReminder{ReminderID: reminder.ID}).AssertFailed()

	saved, err := model.Query[models.Reminder]().Find(client.Context(), reminder.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SyncStatus != models.SyncFailed || saved.LastError == nil || !strings.Contains(*saved.LastError, "503") {
		t.Errorf("status = %s, last_error = %v; want failed with the 503", saved.SyncStatus, saved.LastError)
	}
}

func TestSyncingWithoutAConnectionKeepsTheReminderInTheApp(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	reminder := addReminder(t, client, application, models.SyncPending, nil)

	client.Attempt(calendarsync.SyncReminder{ReminderID: reminder.ID}).AssertSucceeded()

	client.AssertDatabaseHas("reminders", db.Values{"id": reminder.ID, "sync_status": "local_only"})
	google.AssertNothingSent()
}

func TestDeletingAnEventThenItsReminder(t *testing.T) {
	client := tests.New(t)
	google := httpclienttest.New(client).
		Respond("/events/evt-1", httpclienttest.Status(http.StatusNoContent)).
		Respond("/events/evt-gone", httpclienttest.Status(http.StatusNotFound))
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncDeleting, new("evt-1"))
	// Deleted in Google already: still fine.
	alreadyGone := addReminder(t, client, application, models.SyncDeleting, new("evt-gone"))

	client.Attempt(calendarsync.DeleteReminderEvent{ReminderID: reminder.ID}).AssertSucceeded()
	client.Attempt(calendarsync.DeleteReminderEvent{ReminderID: alreadyGone.ID}).AssertSucceeded()

	client.AssertDatabaseEmpty("reminders")
	if len(sent(google, http.MethodDelete, "/calendars/cal-1/events/evt-1")) != 1 {
		t.Error("the event wasn't deleted from Google")
	}
}
