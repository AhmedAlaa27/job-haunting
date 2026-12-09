package applications

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/calendarsync"
	"app/models"
	"app/tracking"
)

// ApplicationForm holds the fields both the create and edit forms send.
type ApplicationForm struct {
	// Company is a name: an existing company of the user's, or a new one to create.
	Company        string                 `json:"company"`
	Title          string                 `json:"title"`
	JobURL         *string                `json:"job_url"`
	Source         models.Source          `json:"source"`
	Location       *string                `json:"location"`
	WorkMode       *models.WorkMode       `json:"work_mode"`
	EmploymentType *models.EmploymentType `json:"employment_type"`
	SalaryMin      *int64                 `json:"salary_min"`
	SalaryMax      *int64                 `json:"salary_max"`
	SalaryCurrency *string                `json:"salary_currency" transform:"uppercase"`
	SalaryPeriod   *models.SalaryPeriod   `json:"salary_period"`
	AppliedAt      *date.Date             `json:"applied_at"`
	ResumeVersion  *string                `json:"resume_version"`
	JobDescription *string                `json:"job_description"`
}

func (f *ApplicationForm) Rules() validation.Rules {
	return validation.For(f, f.fields()...)
}

func (f *ApplicationForm) fields() []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Company, rule.Required, rule.Max(255)),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.JobURL, rule.Max(2048), rule.URL),
		rule.Field(&f.Source, rule.Required, rule.In(models.Sources...)),
		rule.Field(&f.Location, rule.Max(255)),
		rule.Field(&f.WorkMode, rule.In(models.WorkModes...)),
		rule.Field(&f.EmploymentType, rule.In(models.EmploymentTypes...)),
		rule.Field(&f.SalaryMin, rule.Min(0)),
		rule.Field(&f.SalaryMax, rule.Min(0), rule.GTE(&f.SalaryMin)),
		rule.Field(&f.SalaryCurrency, rule.Size(3)),
		rule.Field(&f.SalaryPeriod, rule.In(models.SalaryPeriods...)),
		rule.Field(&f.ResumeVersion, rule.Max(255)),
		rule.Field(&f.JobDescription, rule.Max(100_000)),
	}
}

// StoreApplication adds the starting status, which only the create form has: later
// status changes go through the pipeline (M4) so each one is recorded on the timeline.
//
// Embedding ApplicationForm "promotes" its fields, so f.Title works on a
// StoreApplication and JSON decoding fills them as if they were declared here.
type StoreApplication struct {
	ApplicationForm
	Status models.Status `json:"status"`
	// Back returns to the page the form was on (the board's quick-add card)
	// instead of opening the new application.
	Back bool `json:"back"`
}

// Rules on StoreApplication hides the promoted ApplicationForm.Rules.
func (f *StoreApplication) Rules() validation.Rules {
	fields := append(f.fields(), rule.Field(&f.Status, rule.Required, rule.In(models.Statuses...)))

	return validation.For(f, fields...)
}

// Filters are the list's query-string options. Invalid values are dropped, which
// shows the unfiltered list instead of an error (r.Query is lenient on purpose).
type Filters struct {
	Status   models.Status   `json:"status"`
	Source   models.Source   `json:"source"`
	WorkMode models.WorkMode `json:"work_mode"`
	Archived bool            `json:"archived"`
	// Sort is "updated" (the default: latest activity first) or "applied".
	Sort string `json:"sort"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.Statuses...)),
		rule.Field(&f.Source, rule.In(models.Sources...)),
		rule.Field(&f.WorkMode, rule.In(models.WorkModes...)),
		rule.Field(&f.Sort, rule.In("updated", "applied")),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Application]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		With("company")
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Source != "" {
		query = query.WhereEq("source", filters.Source)
	}
	if filters.WorkMode != "" {
		query = query.WhereEq("work_mode", filters.WorkMode)
	}
	if filters.Archived {
		query = query.WhereNotNull("archived_at")
	} else {
		query = query.WhereNull("archived_at")
	}
	if filters.Sort == "applied" {
		// SQLite sorts NULL lowest, so applications without a date come last.
		query = query.Latest("applied_at")
	}

	applications, err := query.Latest("updated_at").Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Applications/Index", inertia.Props{
		"applications": applications,
		"filters":      filters,
	})
}

func Create(r *web.Request) *web.Response {
	return renderForm(r, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreApplication]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	application := models.Application{UserID: user.ID, Status: form.Status}
	form.apply(&application)

	// Creating the company and the application together means a failure leaves neither.
	// tracking.CreateApplication's own transaction nests inside this one.
	err = db.Transaction(r, func(ctx context.Context) error {
		company, err := tracking.FirstOrCreateCompany(ctx, user.ID, form.Company)
		if err != nil {
			return err
		}
		application.CompanyID = company.ID

		return tracking.CreateApplication(ctx, &application)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Application added.")
	if form.Back {
		return web.Back()
	}

	return web.RedirectRoute("applications.show", "application", application.ID)
}

func Show(r *web.Request) *web.Response {
	application, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &application, "company", "contacts"); err != nil {
		return web.Fail(err)
	}
	err = model.LoadQuery(r, &application, "events", func(q *model.Builder[models.ApplicationEvent]) *model.Builder[models.ApplicationEvent] {
		return q.Latest("occurred_at").Latest("id")
	})
	if err != nil {
		return web.Fail(err)
	}

	err = model.LoadQuery(r, &application, "reminders", func(q *model.Builder[models.Reminder]) *model.Builder[models.Reminder] {
		return q.WhereNe("sync_status", models.SyncDeleting).OrderBy("starts_at")
	})
	if err != nil {
		return web.Fail(err)
	}
	calendarConnected, err := calendarsync.Connected(r, application.UserID)
	if err != nil {
		return web.Fail(err)
	}

	// Every contact of the user's, for the "link a contact" picker.
	contacts, err := model.Query[models.Contact]().
		WhereEq("user_id", application.UserID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Applications/Show", inertia.Props{
		"application":       application,
		"contacts":          contacts,
		"calendarConnected": calendarConnected,
	})
}

func Edit(r *web.Request) *web.Response {
	application, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &application, "company"); err != nil {
		return web.Fail(err)
	}

	return renderForm(r, &application)
}

func Update(r *web.Request) *web.Response {
	application, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ApplicationForm]()
	if err != nil {
		return web.Fail(err)
	}

	form.apply(&application)
	err = db.Transaction(r, func(ctx context.Context) error {
		company, err := tracking.FirstOrCreateCompany(ctx, application.UserID, form.Company)
		if err != nil {
			return err
		}
		application.CompanyID = company.ID
		if err := model.Save(ctx, &application); err != nil {
			return err
		}

		return tracking.IndexApplication(ctx, &application)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Application saved.")

	return web.RedirectRoute("applications.show", "application", application.ID)
}

func Destroy(r *web.Request) *web.Response {
	application, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	// The timeline goes with it: application_events cascade on delete.
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &application); err != nil {
			return err
		}

		return tracking.UnindexApplication(ctx, application.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Application deleted.")

	return web.RedirectRoute("applications.index")
}

// apply copies the editable fields onto the application. Status, ownership and
// the company (which may need creating) are set by the caller.
func (f *ApplicationForm) apply(a *models.Application) {
	a.Title = f.Title
	a.JobURL = f.JobURL
	a.Source = f.Source
	a.Location = f.Location
	a.WorkMode = f.WorkMode
	a.EmploymentType = f.EmploymentType
	a.SalaryMin = f.SalaryMin
	a.SalaryMax = f.SalaryMax
	a.SalaryCurrency = f.SalaryCurrency
	a.SalaryPeriod = f.SalaryPeriod
	a.AppliedAt = f.AppliedAt
	a.ResumeVersion = f.ResumeVersion
	a.JobDescription = f.JobDescription
}

// renderForm shows the create form (application nil) or the edit form, with the
// user's company names for the company field's suggestions.
func renderForm(r *web.Request, application *models.Application) *web.Response {
	names, err := model.Query[models.Company]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		OrderBy("name").
		Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Applications/Form", inertia.Props{
		"application":  application,
		"companyNames": names,
	})
}

// find loads the application in the route and 404s unless the current user owns it.
func find(r *web.Request) (models.Application, error) {
	application, err := model.FromRoute[models.Application](r, "application")
	if err != nil {
		return application, err
	}

	return application, auth.Authorize(r, models.ManageApplication(&application))
}
