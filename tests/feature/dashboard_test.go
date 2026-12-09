package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tracking"
)

func TestTheBoardShowsMyActiveApplicationsInOrder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))
	add := func(title string) models.Application {
		a := models.Application{UserID: user.ID, CompanyID: company.ID, Title: title, Source: models.SourceOther, Status: models.StatusSaved}
		if err := tracking.CreateApplication(client.Context(), &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	add("Older")
	newer := add("Newer") // new cards go on top
	archived := add("Archived")
	if err := tracking.Archive(client.Context(), &archived); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.Application) // someone else's

	client.ActingAs(&user).Get("/").
		AssertInertia("Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("applications", 2).
				First("applications", func(a *webtest.JSON) {
					a.Equals("id", newer.ID).Has("company").Etc()
				})
		})
}

func TestDroppingACardSavesItsColumnAndPosition(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	first := ownApplication(client, user)
	second := ownApplication(client, user)
	as := client.ActingAs(&user)

	as.Patch("/applications/"+id(first.ID)+"/status", url.Values{"status": {"screening"}})
	as.Patch("/applications/"+id(second.ID)+"/status", url.Values{"status": {"screening"}, "position": {"1"}})

	order, err := model.Query[models.Application]().WhereEq("status", "screening").OrderBy("position").Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 || order[0] != first.ID || order[1] != second.ID {
		t.Errorf("screening column = %v, want [%d %d]", order, first.ID, second.ID)
	}
}

func TestQuickAddStaysOnTheBoard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	form := applicationForm("Acme", "Designer")
	form.Set("back", "1")
	client.ActingAs(&user).From("/").Post("/applications", form).
		AssertRedirect("/")

	client.AssertDatabaseHas("applications", db.Values{"title": "Designer", "status": "saved"})
}
