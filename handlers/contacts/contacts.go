package contacts

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

type ContactForm struct {
	Name string `json:"name"`
	// Company is a name: an existing company of the user's, a new one to create, or empty.
	Company     *string `json:"company"`
	JobTitle    *string `json:"job_title"`
	Email       *string `json:"email" transform:"lowercase"`
	Phone       *string `json:"phone"`
	LinkedInURL *string `json:"linkedin_url"`
	Notes       *string `json:"notes"`
}

func (f *ContactForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Company, rule.Max(255)),
		rule.Field(&f.JobTitle, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.LinkedInURL, rule.URL, rule.Max(2048)),
		rule.Field(&f.Notes, rule.Max(10_000)),
	)
}

// apply copies the form onto the contact, finding or creating its company.
func (f *ContactForm) apply(ctx context.Context, c *models.Contact) error {
	c.Name = f.Name
	c.JobTitle = f.JobTitle
	c.Email = f.Email
	c.Phone = f.Phone
	c.LinkedInURL = f.LinkedInURL
	c.Notes = f.Notes
	c.CompanyID = nil
	if f.Company != nil {
		company, err := tracking.FirstOrCreateCompany(ctx, c.UserID, *f.Company)
		if err != nil {
			return err
		}
		c.CompanyID = &company.ID
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	contacts, err := model.Query[models.Contact]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		With("company").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Index", inertia.Props{"contacts": contacts})
}

func Create(r *web.Request) *web.Response {
	return renderForm(r, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}

	contact := models.Contact{UserID: models.CurrentUser(r).ID}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := form.apply(ctx, &contact); err != nil {
			return err
		}

		if err := model.Create(ctx, &contact); err != nil {
			return err
		}

		return tracking.IndexContact(ctx, &contact)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Contact added.")

	return web.RedirectRoute("contacts.show", "contact", contact.ID)
}

func Show(r *web.Request) *web.Response {
	contact, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &contact, "company", "applications.company"); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Show", inertia.Props{"contact": contact})
}

func Edit(r *web.Request) *web.Response {
	contact, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &contact, "company"); err != nil {
		return web.Fail(err)
	}

	return renderForm(r, &contact)
}

func Update(r *web.Request) *web.Response {
	contact, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := form.apply(ctx, &contact); err != nil {
			return err
		}

		if err := model.Save(ctx, &contact); err != nil {
			return err
		}

		return tracking.IndexContact(ctx, &contact)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Contact saved.")

	return web.RedirectRoute("contacts.show", "contact", contact.ID)
}

func Destroy(r *web.Request) *web.Response {
	contact, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	// Its links to applications go with it (application_contacts cascades).
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &contact); err != nil {
			return err
		}

		return tracking.Unindex(ctx, tracking.KindContact, contact.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Contact deleted.")

	return web.RedirectRoute("contacts.index")
}

// renderForm shows the create form (contact nil) or the edit form, with the user's
// company names for the company field's suggestions.
func renderForm(r *web.Request, contact *models.Contact) *web.Response {
	names, err := model.Query[models.Company]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		OrderBy("name").
		Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Form", inertia.Props{"contact": contact, "companyNames": names})
}

// find loads the contact in the route and 404s unless the current user owns it.
func find(r *web.Request) (models.Contact, error) {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return contact, err
	}

	return contact, auth.Authorize(r, models.ManageContact(&contact))
}
