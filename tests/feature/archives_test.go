package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanArchiveAndRestoreAnApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/archive"

	as.Post(path, nil).AssertFlash("status", "Application archived.")
	as.Get("/applications").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("applications", 0) })
	as.Get("/applications?archived=1").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("applications", 1) })

	as.Delete(path).AssertFlash("status", "Application restored.")
	client.AssertDatabaseHas("applications", db.Values{"id": application.ID, "archived_at": nil})
}

func TestUsersCannotArchiveSomeoneElsesApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Application)

	client.ActingAs(&user).Post("/applications/"+id(theirs.ID)+"/archive", nil).AssertNotFound()

	client.AssertDatabaseHas("applications", db.Values{"id": theirs.ID, "archived_at": nil})
}
