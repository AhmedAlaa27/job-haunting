package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestTheSearchPageFindsWhatTheFormsSaved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)
	as.Post("/applications", applicationForm("Acme", "Backend Engineer"))
	as.Post("/contacts", url.Values{"name": {"Jane Doe"}, "company": {"Acme"}})

	as.Get("/search?q=acme").
		AssertInertia("Search").
		AssertProp("q", "acme").
		AssertInertiaMatches(func(props *webtest.JSON) {
			// The company, the application at it, and the contact who works there.
			props.Count("results", 3)
		})
}

func TestSearchDoesNotShowOtherUsersData(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	someone := client.Create(factories.User)
	client.ActingAs(&someone).Post("/contacts", url.Values{"name": {"Secret Person"}})

	client.ActingAs(&user).Get("/search?q=secret").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("results", 0) })
}

func TestDeletingAContactRemovesItFromSearch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)
	as.Post("/contacts", url.Values{"name": {"Jane Doe"}})
	contactID := as.Get("/search?q=jane").Prop[int64]("results.0.ref_id")

	as.Delete("/contacts/" + id(contactID))

	as.Get("/search?q=jane").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("results", 0) })
}

func TestAnEmptySearchShowsNoResults(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/search").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("results", 0) })
}
