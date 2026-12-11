package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// ownApplication creates an application, with its own company, that belongs to user.
func ownApplication(client *laraveltest.Client, user models.User) models.Application {
	company := client.Create(factories.Company.For("user", user))

	return client.Create(factories.Application.For("user", user).For("company", company))
}

func applicationForm(company, title string) url.Values {
	return url.Values{"company": {company}, "title": {title}, "source": {"linkedin"}, "status": {"saved"}}
}

func TestTheApplicationsListShowsOnlyMyApplications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := ownApplication(client, user)
	client.Create(factories.Application) // someone else's

	client.ActingAs(&user).Get("/applications").
		AssertOK().
		AssertInertia("Applications/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("applications", 1).
				First("applications", func(a *webtest.JSON) { a.Equals("id", mine.ID).Etc() })
		})
}

func TestUsersCanAddAnApplicationWithANewCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	form := applicationForm("Acme", "Backend Engineer")
	form.Set("status", "applied")
	form.Set("work_mode", "remote")
	form.Set("salary_min", "1000")
	form.Set("salary_max", "2000")
	form.Set("salary_currency", "usd")
	form.Set("salary_period", "month")
	client.ActingAs(&user).Post("/applications", form).AssertFlash("status", "Application added.")

	company, err := model.Query[models.Company]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil || company.Name != "Acme" {
		t.Fatalf("company = %+v, err = %v; want a new company named Acme", company, err)
	}
	application, err := model.Query[models.Application]().WhereEq("company_id", company.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if application.Status != models.StatusApplied || *application.SalaryCurrency != "USD" {
		t.Errorf("status = %s, currency = %s; want applied and USD", application.Status, *application.SalaryCurrency)
	}
	client.AssertDatabaseHas("application_events", db.Values{"application_id": application.ID, "type": "created"})
	// Starting at "applied" with no date fills in today (DESIGN.md §8.2).
	if application.AppliedAt == nil || *application.AppliedAt != date.Today(client.Context()) {
		t.Errorf("applied_at = %v, want today", application.AppliedAt)
	}
}

func TestAddingAnApplicationReusesAnExistingCompanyIgnoringCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Company.For("user", user).State(named("Acme")))

	client.ActingAs(&user).Post("/applications", applicationForm("acme", "Designer"))

	client.AssertDatabaseCount("companies", 1)
}

func TestApplicationsAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/applications", url.Values{
		"source":     {"carrier-pigeon"},
		"status":     {"hired"},
		"work_mode":  {"space"},
		"salary_min": {"5000"},
		"salary_max": {"100"},
		"job_url":    {"not a url"},
	}).AssertInvalid("company", "title", "source", "status", "work_mode", "salary_max", "job_url")

	client.AssertDatabaseEmpty("applications")
}

// The database keeps its own list of sources, so it must accept each one in models.Sources.
func TestEverySourceCanBeSaved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, source := range models.Sources {
		form := applicationForm("Acme", "Engineer")
		form.Set("source", string(source))
		client.ActingAs(&user).Post("/applications", form).AssertFlash("status", "Application added.")
	}

	client.AssertDatabaseCount("applications", len(models.Sources))
}

func TestUsersCanEditAnApplicationButNotItsStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	form := applicationForm("Globex", "Staff Engineer")
	form.Set("status", "offer") // ignored: status changes belong to the pipeline
	client.ActingAs(&user).Put("/applications/"+id(application.ID), form).
		AssertRedirect("/applications/" + id(application.ID))

	client.AssertDatabaseHas("applications", db.Values{"id": application.ID, "title": "Staff Engineer", "status": "saved"})
	client.AssertDatabaseHas("companies", db.Values{"user_id": user.ID, "name": "Globex"})
}

func TestUsersCanDeleteAnApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Delete("/applications/" + id(application.ID)).AssertRedirect("/applications")

	client.AssertDatabaseEmpty("applications")
}

func TestTheApplicationPageShowsItsCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	application := ownApplication(client, user)

	client.ActingAs(&user).Get("/applications/"+id(application.ID)).
		AssertInertia("Applications/Show").
		AssertProp("application.title", application.Title).
		AssertProp("application.company.id", application.CompanyID)
}

func TestUsersCannotSeeOrChangeSomeoneElsesApplication(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Application)
	path := "/applications/" + id(theirs.ID)
	as := client.ActingAs(&user)

	as.Get(path).AssertNotFound()
	as.Get(path + "/edit").AssertNotFound()
	as.Put(path, applicationForm("Hacked", "Hacked")).AssertNotFound()
	as.Delete(path).AssertNotFound()

	client.AssertDatabaseHas("applications", db.Values{"id": theirs.ID, "title": theirs.Title})
}

func TestTheApplicationsListCanBeFiltered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))
	withStatus := func(status models.Status) func(*factory.Faker, *models.Application) {
		return func(_ *factory.Faker, a *models.Application) { a.Status = status }
	}
	applied := client.Create(factories.Application.For("user", user).For("company", company).State(withStatus(models.StatusApplied)))
	client.Create(factories.Application.For("user", user).For("company", company).State(withStatus(models.StatusSaved)))

	client.ActingAs(&user).Get("/applications?status=applied").
		AssertProp("filters.status", "applied").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("applications", 1).
				First("applications", func(a *webtest.JSON) { a.Equals("id", applied.ID).Etc() })
		})

	// An unknown value is ignored rather than failing the page.
	client.ActingAs(&user).Get("/applications?status=hired").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("applications", 2) })
}

func TestTheApplicationPageShowsItsTimeline(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/applications", applicationForm("Acme", "Designer"))
	application, err := model.Query[models.Application]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/applications/"+id(application.ID)).
		AssertProp("application.events.0.type", "created")
}
