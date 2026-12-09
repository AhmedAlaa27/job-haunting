package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func linkForm(contactID int64, role string) url.Values {
	return url.Values{"contact_id": {id(contactID)}, "role": {role}}
}

func TestUsersCanLinkAndUnlinkAContact(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	contact := client.Create(factories.Contact.For("user", user))
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/contacts"

	as.Post(path, linkForm(contact.ID, "hiring_manager")).AssertFlash("status", "Contact linked.")
	client.AssertDatabaseHas("application_contacts", db.Values{
		"application_id": application.ID, "contact_id": contact.ID, "role": "hiring_manager",
	})
	as.Get("/applications/"+id(application.ID)).
		AssertProp("application.contacts.0.id", contact.ID).
		AssertProp("application.contacts.0.join.role", "hiring_manager")
	as.Get("/contacts/"+id(contact.ID)).
		AssertProp("contact.applications.0.id", application.ID).
		AssertProp("contact.applications.0.join.role", "hiring_manager").
		AssertProp("contact.applications.0.company.id", application.CompanyID)

	as.Delete(path+"/"+id(contact.ID)).AssertFlash("status", "Contact removed from this application.")
	client.AssertDatabaseEmpty("application_contacts")
}

func TestAContactCanOnlyBeLinkedOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	contact := client.Create(factories.Contact.For("user", user))
	as := client.ActingAs(&user)
	path := "/applications/" + id(application.ID) + "/contacts"

	as.Post(path, linkForm(contact.ID, "recruiter"))
	as.Post(path, linkForm(contact.ID, "referrer")).AssertInvalid("contact_id")

	client.AssertDatabaseCount("application_contacts", 1)
}

func TestLinkingIsValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	contact := client.Create(factories.Contact.For("user", user))

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/contacts", linkForm(contact.ID, "boss")).
		AssertInvalid("role")
}

func TestUsersCannotLinkSomeoneElsesContact(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	theirs := client.Create(factories.Contact)

	client.ActingAs(&user).Post("/applications/"+id(application.ID)+"/contacts", linkForm(theirs.ID, "recruiter")).
		AssertInvalid("contact_id")

	client.AssertDatabaseEmpty("application_contacts")
}

func TestUsersCannotLinkContactsToSomeoneElsesApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Application)
	contact := client.Create(factories.Contact.For("user", user))

	client.ActingAs(&user).Post("/applications/"+id(theirs.ID)+"/contacts", linkForm(contact.ID, "recruiter")).
		AssertNotFound()
}

func TestUnlinkingAContactThatIsNotLinkedIsNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	contact := client.Create(factories.Contact.For("user", user))

	client.ActingAs(&user).Delete("/applications/" + id(application.ID) + "/contacts/" + id(contact.ID)).
		AssertNotFound()
}
