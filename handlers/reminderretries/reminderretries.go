// Package reminderretries queues another sync attempt for a reminder whose sync failed.
package reminderretries

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

func Store(r *web.Request) *web.Response {
	reminder, err := model.Query[models.Reminder]().With("application").FromRoute(r, "reminder")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageApplication(reminder.Application)); err != nil {
		return web.Fail(err)
	}
	if reminder.SyncStatus != models.SyncFailed {
		return web.Back()
	}

	if err := tracking.RetrySync(r, reminder.Application, &reminder); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Trying the calendar sync again.")

	return web.Back()
}
