// Package archives archives an application (Store) or brings it back (Destroy).
package archives

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

func Store(r *web.Request) *web.Response {
	application, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := tracking.Archive(r, &application); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Application archived.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	application, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := tracking.Unarchive(r, &application); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Application restored.")

	return web.Back()
}

func find(r *web.Request) (models.Application, error) {
	application, err := model.FromRoute[models.Application](r, "application")
	if err != nil {
		return application, err
	}

	return application, auth.Authorize(r, models.ManageApplication(&application))
}
