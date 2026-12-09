package reminders

import (
	"time"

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

type ReminderForm struct {
	Kind  models.ReminderKind `json:"kind"`
	Title string              `json:"title"`
	Notes *string             `json:"notes"`
	// StartsAt and EndsAt are datetime-local values in the user's timezone.
	// Without an end, the reminder lasts an hour.
	StartsAt            string  `json:"starts_at"`
	EndsAt              *string `json:"ends_at"`
	RemindMinutesBefore int64   `json:"remind_minutes_before"`
}

func (f *ReminderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.ReminderKinds...)),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(10_000)),
		rule.Field(&f.StartsAt, rule.Required, rule.DateFormat(models.LocalTimeLayout)),
		rule.Field(&f.EndsAt, rule.DateFormat(models.LocalTimeLayout)),
		// Google Calendar allows popup reminders up to four weeks ahead.
		rule.Field(&f.RemindMinutesBefore, rule.Min(0), rule.Max(40_320)),
	)
}

// times converts the form's local times to UTC, defaulting the end to an hour later.
func (f *ReminderForm) times(user *models.User) (start, end time.Time, err error) {
	if start, err = user.ParseLocalTime(f.StartsAt); err != nil {
		return
	}
	end = start.Add(time.Hour)
	if f.EndsAt != nil {
		end, err = user.ParseLocalTime(*f.EndsAt)
	}

	return
}

func Store(r *web.Request) *web.Response {
	application, err := findApplication(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReminderForm]()
	if err != nil {
		return web.Fail(err)
	}
	start, end, err := form.times(models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !end.After(start) {
		return web.Invalid("ends_at", "The end must be after the start.")
	}

	reminder := models.Reminder{
		Kind:                form.Kind,
		Title:               form.Title,
		Notes:               form.Notes,
		StartsAt:            start,
		EndsAt:              end,
		RemindMinutesBefore: form.RemindMinutesBefore,
	}
	if err := tracking.CreateReminder(r, &application, &reminder); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Reminder added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	application, reminder, err := findReminder(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReminderForm]()
	if err != nil {
		return web.Fail(err)
	}
	start, end, err := form.times(models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !end.After(start) {
		return web.Invalid("ends_at", "The end must be after the start.")
	}

	err = tracking.UpdateReminder(r, &application, &reminder, db.Values{
		"kind":                  form.Kind,
		"title":                 form.Title,
		"notes":                 form.Notes,
		"starts_at":             start,
		"ends_at":               end,
		"remind_minutes_before": form.RemindMinutesBefore,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Reminder saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	application, reminder, err := findReminder(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := tracking.DeleteReminder(r, &application, &reminder); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Reminder deleted.")

	return web.Back()
}

func findApplication(r *web.Request) (models.Application, error) {
	application, err := model.FromRoute[models.Application](r, "application")
	if err != nil {
		return application, err
	}

	return application, auth.Authorize(r, models.ManageApplication(&application))
}

// findReminder 404s unless the {reminder} belongs to the {application}, which the
// user owns, and isn't already on its way out.
func findReminder(r *web.Request) (models.Application, models.Reminder, error) {
	application, err := findApplication(r)
	if err != nil {
		return application, models.Reminder{}, err
	}
	reminder, err := model.FromRoute[models.Reminder](r, "reminder")
	if err != nil {
		return application, reminder, err
	}
	if reminder.ApplicationID != application.ID || reminder.SyncStatus == models.SyncDeleting {
		return application, reminder, auth.DenyAsNotFound()
	}

	return application, reminder, nil
}
