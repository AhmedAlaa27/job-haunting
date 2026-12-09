package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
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

	// Each card shows its next upcoming reminder. Reminders come soonest first, so
	// the first one seen for an application is its next.
	upcoming, err := model.Query[models.Reminder]().
		WhereIn("application_id", db.Table("applications").Select("id").WhereEq("user_id", models.CurrentUser(r).ID)).
		Where("starts_at", ">=", date.Now(r)).
		WhereNe("sync_status", models.SyncDeleting).
		OrderBy("starts_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	next := map[int64]models.Reminder{}
	for _, reminder := range upcoming {
		if _, seen := next[reminder.ApplicationID]; !seen {
			next[reminder.ApplicationID] = reminder
		}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"applications":  applications,
		"nextReminders": next,
		// The page counts "days since last update" from this, not from the browser's
		// clock, so the server-side render and the browser agree.
		"now": date.Now(r),
	})
}
