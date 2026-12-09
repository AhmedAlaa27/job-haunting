// Package appcontacts links a contact to an application (Store) or unlinks it (Destroy).
package appcontacts

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

type Link struct {
	ContactID int64              `json:"contact_id"`
	Role      models.ContactRole `json:"role"`

	// Set by the handler, so the contact must be one of the current user's.
	userID int64
}

func (f *Link) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ContactID, rule.Required, model.Exists[models.Contact]().Where("user_id", f.userID)),
		rule.Field(&f.Role, rule.Required, rule.In(models.ContactRoles...)),
	)
}

func Store(r *web.Request) *web.Response {
	application, err := findApplication(r)
	if err != nil {
		return web.Fail(err)
	}

	form := Link{userID: application.UserID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	contact, err := model.Query[models.Contact]().Find(r, form.ContactID)
	if err != nil {
		return web.Fail(err)
	}

	err = tracking.LinkContact(r, &application, &contact, form.Role)
	if errors.Is(err, tracking.ErrAlreadyLinked) {
		return web.Invalid("contact_id", "This contact is already on this application.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Contact linked.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	application, err := findApplication(r)
	if err != nil {
		return web.Fail(err)
	}
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageContact(&contact)); err != nil {
		return web.Fail(err)
	}

	removed, err := tracking.UnlinkContact(r, &application, &contact)
	if err != nil {
		return web.Fail(err)
	}
	if !removed {
		return web.Abort(http.StatusNotFound)
	}

	inertia.Flash(r, "status", "Contact removed from this application.")

	return web.Back()
}

func findApplication(r *web.Request) (models.Application, error) {
	application, err := model.FromRoute[models.Application](r, "application")
	if err != nil {
		return application, err
	}

	return application, auth.Authorize(r, models.ManageApplication(&application))
}
