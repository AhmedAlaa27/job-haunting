package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func id(n int64) string { return strconv.FormatInt(n, 10) }

func named(name string) func(*factory.Faker, *models.Company) {
	return func(_ *factory.Faker, c *models.Company) { c.Name = name }
}

func TestTheCompaniesListShowsOnlyMyCompaniesWithCounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)
	client.Create(factories.Company) // someone else's

	client.ActingAs(&user).Get("/companies").
		AssertInertia("Companies/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("companies", 1).First("companies", func(c *webtest.JSON) {
				c.Equals("id", application.CompanyID).Equals("applications_count", 1).Etc()
			})
		})
}

func TestUsersCanAddACompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/companies", url.Values{"name": {"Acme"}, "website": {"https://acme.example"}}).
		AssertFlash("status", "Company added.")

	client.AssertDatabaseHas("companies", db.Values{"user_id": user.ID, "name": "Acme", "website": "https://acme.example"})
}

func TestCompanyNamesAreUniquePerUserIgnoringCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Company.For("user", user).State(named("Acme")))
	client.Create(factories.Company.State(named("Globex"))) // someone else's

	as := client.ActingAs(&user)
	as.Post("/companies", url.Values{"name": {"ACME"}}).AssertInvalid("name")
	as.Post("/companies", url.Values{"name": {"Globex"}}).AssertValid()
}

func TestUsersCanEditACompanyAndKeepItsName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user).State(named("Acme")))

	client.ActingAs(&user).Put("/companies/"+id(company.ID), url.Values{"name": {"Acme"}, "location": {"Cairo"}}).
		AssertRedirect("/companies/" + id(company.ID))

	client.AssertDatabaseHas("companies", db.Values{"id": company.ID, "location": "Cairo"})
}

func TestACompanyWithApplicationsCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Delete("/companies/"+id(application.CompanyID)).
		AssertFlash("status", "This company still has applications. Delete or move them first.")

	client.AssertDatabaseCount("companies", 1)
}

func TestUsersCanDeleteAnUnusedCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))

	client.ActingAs(&user).Delete("/companies/" + id(company.ID)).AssertRedirect("/companies")

	client.AssertDatabaseEmpty("companies")
}

func TestUsersCannotSeeOrChangeSomeoneElsesCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Company)
	path := "/companies/" + id(theirs.ID)
	as := client.ActingAs(&user)

	as.Get(path).AssertNotFound()
	as.Get(path + "/edit").AssertNotFound()
	as.Put(path, url.Values{"name": {"Hacked"}}).AssertNotFound()
	as.Delete(path).AssertNotFound()

	client.AssertDatabaseHas("companies", db.Values{"id": theirs.ID, "name": theirs.Name})
}

func TestTheCompanyPageListsItsContacts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))
	contact := client.Create(factories.Contact.For("user", user).For("company", company))

	client.ActingAs(&user).Get("/companies/"+id(company.ID)).
		AssertInertia("Companies/Show").
		AssertProp("company.contacts.0.id", contact.ID)
}
