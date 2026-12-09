package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/calendarsync"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// connectCalendar gives user a Google Calendar connection whose token is valid for an hour.
func connectCalendar(t *testing.T, client *laraveltest.Client, user models.User, calendarID *string) models.GoogleConnection {
	t.Helper()
	conn := models.GoogleConnection{
		UserID:      user.ID,
		GoogleEmail: "owner@gmail.example",
		Token: &crypt.Encrypted[social.Token]{Value: social.Token{
			Access: "access-1", Refresh: "refresh-1", ExpiresAt: time.Now().Add(time.Hour),
		}},
		CalendarID:  calendarID,
		ConnectedAt: time.Now(),
	}
	if err := model.Create(client.Context(), &conn); err != nil {
		t.Fatal(err)
	}

	return conn
}

// addReminder inserts a reminder directly, as a test fixture.
func addReminder(t *testing.T, client *laraveltest.Client, application models.Application, status models.SyncStatus, eventID *string) models.Reminder {
	t.Helper()
	start := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Minute)
	reminder := models.Reminder{
		ApplicationID: application.ID, Kind: models.ReminderInterview, Title: "Interview",
		StartsAt: start, EndsAt: start.Add(time.Hour), RemindMinutesBefore: 30,
		SyncStatus: status, GoogleEventID: eventID,
	}
	if err := model.Create(client.Context(), &reminder); err != nil {
		t.Fatal(err)
	}

	return reminder
}

func reminderForm(title string) url.Values {
	return url.Values{"kind": {"interview"}, "title": {title}, "starts_at": {"2026-12-20T10:00"}, "remind_minutes_before": {"30"}}
}

func TestRemindersStayInTheAppWithoutACalendar(t *testing.T) {
	client := tests.New(t)
	jobs := queuetest.New(client)
	user := client.Create(factories.User) // Africa/Cairo, UTC+2
	application := ownApplication(client, user)

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/reminders", reminderForm("Tech interview")).
		AssertFlash("status", "Reminder added.")

	reminder, err := model.Query[models.Reminder]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if reminder.SyncStatus != models.SyncLocalOnly {
		t.Errorf("sync_status = %s, want local_only", reminder.SyncStatus)
	}
	// 10:00 in Cairo is 08:00 UTC; with no end given, it lasts an hour.
	if want := time.Date(2026, time.December, 20, 8, 0, 0, 0, time.UTC); !reminder.StartsAt.Equal(want) || !reminder.EndsAt.Equal(want.Add(time.Hour)) {
		t.Errorf("starts/ends = %v/%v, want %v + 1h", reminder.StartsAt, reminder.EndsAt, want)
	}
	client.AssertDatabaseHas("application_events", db.Values{"type": "interview", "title": "Tech interview"})
	jobs.AssertNothingPushed()
}

func TestRemindersAreQueuedWhenTheCalendarIsConnected(t *testing.T) {
	client := tests.New(t)
	jobs := queuetest.New(client)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, nil)

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/reminders", reminderForm("Tech interview"))

	reminder, err := model.Query[models.Reminder]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if reminder.SyncStatus != models.SyncPending {
		t.Errorf("sync_status = %s, want pending", reminder.SyncStatus)
	}
	jobs.AssertPushed(func(j queuetest.Job[calendarsync.SyncReminder]) bool { return j.Job.ReminderID == reminder.ID })
}

func TestRemindersAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/reminders"

	as.Post(path, url.Values{"kind": {"party"}, "starts_at": {"tomorrow"}}).AssertInvalid("kind", "title", "starts_at")

	form := reminderForm("Backwards")
	form.Set("ends_at", "2026-12-20T09:00")
	as.Post(path, form).AssertInvalid("ends_at")

	client.AssertDatabaseEmpty("reminders")
}

func TestEditingAReminderQueuesItsUpdate(t *testing.T) {
	client := tests.New(t)
	jobs := queuetest.New(client)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncSynced, new("evt-1"))

	client.ActingAs(&user).Put("/applications/"+id(application.ID)+"/reminders/"+id(reminder.ID), reminderForm("Moved interview")).
		AssertFlash("status", "Reminder saved.")

	client.AssertDatabaseHas("reminders", db.Values{"id": reminder.ID, "title": "Moved interview", "sync_status": "pending"})
	jobs.AssertPushedTimes[calendarsync.SyncReminder](1)
}

func TestDeletingASyncedReminderRemovesItsEventFirst(t *testing.T) {
	client := tests.New(t)
	jobs := queuetest.New(client)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	synced := addReminder(t, client, application, models.SyncSynced, new("evt-1"))
	appOnly := addReminder(t, client, application, models.SyncLocalOnly, nil)
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/reminders/"

	as.Delete(path + id(synced.ID))
	client.AssertDatabaseHas("reminders", db.Values{"id": synced.ID, "sync_status": "deleting"})
	jobs.AssertPushed(func(j queuetest.Job[calendarsync.DeleteReminderEvent]) bool { return j.Job.ReminderID == synced.ID })

	// Nothing in Google to remove: the row goes at once.
	as.Delete(path + id(appOnly.ID))
	client.AssertDatabaseMissing("reminders", db.Values{"id": appOnly.ID})

	// A reminder on its way out can't be edited.
	as.Put(path+id(synced.ID), reminderForm("Too late")).AssertNotFound()
}

func TestAFailedSyncCanBeRetried(t *testing.T) {
	client := tests.New(t)
	jobs := queuetest.New(client)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	connectCalendar(t, client, user, new("cal-1"))
	reminder := addReminder(t, client, application, models.SyncFailed, nil)

	client.ActingAs(&user).Post("/reminders/"+id(reminder.ID)+"/retry", nil).
		AssertFlash("status", "Trying the calendar sync again.")

	client.AssertDatabaseHas("reminders", db.Values{"id": reminder.ID, "sync_status": "pending"})
	jobs.AssertPushedTimes[calendarsync.SyncReminder](1)
}

func TestUsersCannotTouchSomeoneElsesReminders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := ownApplication(client, user)
	theirs := client.Create(factories.Application)
	theirReminder := addReminder(t, client, theirs, models.SyncFailed, nil)
	as := client.ActingAs(&user)

	as.Post("/applications/"+id(theirs.ID)+"/reminders", reminderForm("Sneaky")).AssertNotFound()
	as.Put("/applications/"+id(theirs.ID)+"/reminders/"+id(theirReminder.ID), reminderForm("Sneaky")).AssertNotFound()
	// My application in the URL doesn't unlock their reminder.
	as.Delete("/applications/" + id(mine.ID) + "/reminders/" + id(theirReminder.ID)).AssertNotFound()
	as.Post("/reminders/"+id(theirReminder.ID)+"/retry", nil).AssertNotFound()

	client.AssertDatabaseHas("reminders", db.Values{"id": theirReminder.ID, "title": "Interview", "sync_status": "failed"})
}
