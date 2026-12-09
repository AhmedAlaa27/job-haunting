package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tracking"
)

func TestUsersCanAddANote(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/notes", url.Values{"body": {"Call went well."}}).
		AssertFlash("status", "Note added.")

	client.AssertDatabaseHas("application_events", db.Values{
		"application_id": application.ID,
		"type":           "note",
		"body":           "Call went well.",
	})
}

func TestABackdatedNoteIsReadInTheUsersTimezone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User) // Africa/Cairo, UTC+2 in December
	application := ownApplication(client, user)

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/notes", url.Values{
		"body":        {"Recruiter called."},
		"occurred_at": {"2026-12-01T10:00"},
	})

	note, err := model.Query[models.ApplicationEvent]().WhereEq("type", "note").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC); !note.OccurredAt.Equal(want) {
		t.Errorf("occurred_at = %v, want %v", note.OccurredAt, want)
	}
}

func TestNotesAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/notes", url.Values{
		"body":        {""},
		"occurred_at": {"yesterday"},
	}).AssertInvalid("body", "occurred_at")
}

func TestUsersCanEditAndDeleteANote(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	note, err := tracking.AddNote(client.Context(), &application, "Draft", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/notes/" + id(note.ID)

	as.Patch(path, url.Values{"body": {"Final"}}).AssertFlash("status", "Note saved.")
	client.AssertDatabaseHas("application_events", db.Values{"id": note.ID, "body": "Final"})

	as.Delete(path).AssertFlash("status", "Note deleted.")
	client.AssertDatabaseCount("application_events", 0)
}

func TestOnlyNotesCanBeChangedFromTheTimeline(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))
	application := models.Application{
		UserID: user.ID, CompanyID: company.ID, Title: "Job", Source: models.SourceLinkedIn, Status: models.StatusSaved,
	}
	if err := tracking.CreateApplication(client.Context(), &application); err != nil {
		t.Fatal(err)
	}
	created, err := model.Query[models.ApplicationEvent]().WhereEq("application_id", application.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/notes/" + id(created.ID)

	as.Patch(path, url.Values{"body": {"Rewritten history"}}).AssertNotFound()
	as.Delete(path).AssertNotFound()

	client.AssertDatabaseHas("application_events", db.Values{"id": created.ID, "type": "created", "body": nil})
}

func TestANoteMustBelongToTheApplicationInTheURL(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	first := ownApplication(client, user)
	second := ownApplication(client, user)
	note, err := tracking.AddNote(client.Context(), &first, "On the first", time.Now())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Delete("/applications/" + id(second.ID) + "/notes/" + id(note.ID)).AssertNotFound()

	client.AssertDatabaseCount("application_events", 1)
}

func TestUsersCannotNoteSomeoneElsesApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Application)

	client.ActingAs(&user).Post("/applications/"+id(theirs.ID)+"/notes", url.Values{"body": {"Hi"}}).AssertNotFound()

	client.AssertDatabaseEmpty("application_events")
}
