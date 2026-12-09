package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestTheContactsListShowsOnlyMyContacts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := client.Create(factories.Contact.For("user", user))
	client.Create(factories.Contact) // someone else's

	client.ActingAs(&user).Get("/contacts").
		AssertInertia("Contacts/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("contacts", 1).First("contacts", func(c *webtest.JSON) { c.Equals("id", mine.ID).Etc() })
		})
}

func TestUsersCanAddAContactAtANewCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/contacts", url.Values{
		"name":    {"Jane Doe"},
		"company": {"Acme"},
		"email":   {"Jane@Acme.example"},
	}).AssertFlash("status", "Contact added.")

	client.AssertDatabaseHas("companies", db.Values{"user_id": user.ID, "name": "Acme"})
	client.AssertDatabaseHas("contacts", db.Values{"user_id": user.ID, "name": "Jane Doe", "email": "jane@acme.example"})
}

func TestContactsAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/contacts", url.Values{
		"email":        {"not-an-email"},
		"linkedin_url": {"linkedin"},
	}).AssertInvalid("name", "email", "linkedin_url")

	client.AssertDatabaseEmpty("contacts")
}

func TestUsersCanEditAContactAndClearItsCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))
	contact := client.Create(factories.Contact.For("user", user).For("company", company))

	client.ActingAs(&user).Put("/contacts/"+id(contact.ID), url.Values{"name": {"Renamed"}, "company": {""}}).
		AssertRedirect("/contacts/" + id(contact.ID))

	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "name": "Renamed", "company_id": nil})
}

func TestDeletingAContactUnlinksItFromApplications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	contact := client.Create(factories.Contact.For("user", user))
	as := client.ActingAs(&user)
	as.Post("/applications/"+id(application.ID)+"/contacts", url.Values{"contact_id": {id(contact.ID)}, "role": {"recruiter"}})

	as.Delete("/contacts/" + id(contact.ID)).AssertRedirect("/contacts")

	client.AssertDatabaseEmpty("contacts")
	client.AssertDatabaseEmpty("application_contacts")
	// The timeline keeps the history.
	client.AssertDatabaseHas("application_events", db.Values{"type": "contact_linked", "title": "Linked " + contact.Name + " as recruiter"})
}

func TestUsersCannotSeeOrChangeSomeoneElsesContact(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Contact)
	path := "/contacts/" + id(theirs.ID)
	as := client.ActingAs(&user)

	as.Get(path).AssertNotFound()
	as.Get(path + "/edit").AssertNotFound()
	as.Put(path, url.Values{"name": {"Hacked"}}).AssertNotFound()
	as.Delete(path).AssertNotFound()

	client.AssertDatabaseHas("contacts", db.Values{"id": theirs.ID, "name": theirs.Name})
}
