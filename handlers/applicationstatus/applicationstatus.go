// Package applicationstatus moves an application to another status, or to another
// place in its column: the board's drag and drop, and the status dropdowns.
package applicationstatus

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

type Move struct {
	Status models.Status `json:"status"`
	// Position in the target column, 0 being the top. Dropdowns leave it out.
	Position int `json:"position"`
}

func (f *Move) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.Statuses...)),
		rule.Field(&f.Position, rule.Min(0)),
	)
}

func Update(r *web.Request) *web.Response {
	application, err := model.FromRoute[models.Application](r, "application")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageApplication(&application)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Move]()
	if err != nil {
		return web.Fail(err)
	}

	changed := application.Status != form.Status
	if err := tracking.MoveApplication(r, &application, form.Status, form.Position); err != nil {
		return web.Fail(err)
	}

	if changed {
		inertia.Flash(r, "status", "Status updated.")
	}

	return web.Back()
}
