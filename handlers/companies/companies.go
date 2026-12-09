package companies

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

type CompanyForm struct {
	Name     string  `json:"name"`
	Website  *string `json:"website"`
	Location *string `json:"location"`
	Notes    *string `json:"notes"`

	// Set by the handler before validating. JSON binding skips unexported fields,
	// so a request can't fill these in.
	userID  int64
	company *models.Company
}

func (f *CompanyForm) Rules() validation.Rules {
	// Names are unique per user, ignoring case, and a company may keep its own name.
	unique := model.Unique[models.Company]().Where("user_id", f.userID).IgnoreCase()
	if f.company != nil {
		unique = unique.Ignore(f.company)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.Website, rule.Max(2048), rule.URL),
		rule.Field(&f.Location, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(10_000)),
	)
}

func Index(r *web.Request) *web.Response {
	companies, err := model.Query[models.Company]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WithCount("applications").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Companies/Index", inertia.Props{"companies": companies})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Companies/Form", inertia.Props{"company": nil})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form := CompanyForm{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	company := models.Company{
		UserID:   user.ID,
		Name:     form.Name,
		Website:  form.Website,
		Location: form.Location,
		Notes:    form.Notes,
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &company); err != nil {
			return err
		}

		return tracking.IndexCompany(ctx, &company)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Company added.")

	return web.RedirectRoute("companies.show", "company", company.ID)
}

func Show(r *web.Request) *web.Response {
	company, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	err = model.LoadQuery(r, &company, "applications", func(q *model.Builder[models.Application]) *model.Builder[models.Application] {
		return q.Latest("updated_at")
	})
	if err != nil {
		return web.Fail(err)
	}
	err = model.LoadQuery(r, &company, "contacts", func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
		return q.OrderBy("name")
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Companies/Show", inertia.Props{"company": company})
}

func Edit(r *web.Request) *web.Response {
	company, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Companies/Form", inertia.Props{"company": company})
}

func Update(r *web.Request) *web.Response {
	company, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form := CompanyForm{userID: company.UserID, company: &company}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	// A rename also rewrites the company's applications and contacts in the index.
	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &company, db.Values{
			"name":     form.Name,
			"website":  form.Website,
			"location": form.Location,
			"notes":    form.Notes,
		})
		if err != nil {
			return err
		}

		return tracking.IndexCompany(ctx, &company)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Company saved.")

	return web.RedirectRoute("companies.show", "company", company.ID)
}

func Destroy(r *web.Request) *web.Response {
	company, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	// The foreign key would refuse this too; checking first gives a friendly message.
	hasApplications, err := model.Query[models.Application]().WhereEq("company_id", company.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasApplications {
		inertia.Flash(r, "status", "This company still has applications. Delete or move them first.")

		return web.Back()
	}

	if err := tracking.DeleteCompany(r, &company); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Company deleted.")

	return web.RedirectRoute("companies.index")
}

// find loads the company in the route and 404s unless the current user owns it.
func find(r *web.Request) (models.Company, error) {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return company, err
	}

	return company, auth.Authorize(r, models.ManageCompany(&company))
}
