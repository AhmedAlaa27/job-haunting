package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show renders the Kanban board: every active application, in board order. The
// page groups them into columns by status.
func Show(r *web.Request) *web.Response {
	applications, err := model.Query[models.Application]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("archived_at").
		With("company").
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"applications": applications,
		// The page counts "days since last update" from this, not from the browser's
		// clock, so the server-side render and the browser agree.
		"now": date.Now(r),
	})
}
