package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanChangeAnApplicationsStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Patch("/applications/"+id(application.ID)+"/status", url.Values{"status": {"interview"}}).
		AssertFlash("status", "Status updated.")

	client.AssertDatabaseHas("applications", db.Values{"id": application.ID, "status": "interview"})
	client.AssertDatabaseHas("application_events", db.Values{
		"application_id": application.ID,
		"type":           "status_change",
		"from_status":    "saved",
		"to_status":      "interview",
	})
}

func TestAnUnknownStatusIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Patch("/applications/"+id(application.ID)+"/status", url.Values{"status": {"hired"}}).
		AssertInvalid("status")

	client.AssertDatabaseEmpty("application_events")
}

func TestUsersCannotMoveSomeoneElsesApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Application)

	client.ActingAs(&user).Patch("/applications/"+id(theirs.ID)+"/status", url.Values{"status": {"offer"}}).
		AssertNotFound()

	client.AssertDatabaseHas("applications", db.Values{"id": theirs.ID, "status": "saved"})
}
