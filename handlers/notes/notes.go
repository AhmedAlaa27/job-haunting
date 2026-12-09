// Package notes adds, edits and deletes the notes on an application's timeline.
package notes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

// localTime is the layout of an <input type="datetime-local"> value. It has no
// timezone, so it is read in the user's own timezone.
const localTime = "2006-01-02T15:04"

type NoteForm struct {
	Body string `json:"body"`
	// OccurredAt is when it happened, for back-dating. Empty means now.
	OccurredAt *string `json:"occurred_at"`
}

func (f *NoteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(10_000)),
		rule.Field(&f.OccurredAt, rule.DateFormat(localTime)),
	)
}

// occurredAt converts the form's local time to a UTC moment, or returns fallback when it's empty.
func (f *NoteForm) occurredAt(user *models.User, fallback time.Time) (time.Time, error) {
	if f.OccurredAt == nil {
		return fallback, nil
	}
	t, err := time.ParseInLocation(localTime, *f.OccurredAt, user.Location())

	return t.UTC(), err
}

func Store(r *web.Request) *web.Response {
	application, err := findApplication(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	occurredAt, err := form.occurredAt(models.CurrentUser(r), date.Now(r))
	if err != nil {
		return web.Fail(err)
	}

	if _, err := tracking.AddNote(r, &application, form.Body, occurredAt); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Note added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	note, err := findNote(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	occurredAt, err := form.occurredAt(models.CurrentUser(r), note.OccurredAt)
	if err != nil {
		return web.Fail(err)
	}

	if err := tracking.UpdateNote(r, &note, form.Body, occurredAt); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Note saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	note, err := findNote(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := tracking.DeleteNote(r, &note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Note deleted.")

	return web.Back()
}

func findApplication(r *web.Request) (models.Application, error) {
	application, err := model.FromRoute[models.Application](r, "application")
	if err != nil {
		return application, err
	}

	return application, auth.Authorize(r, models.ManageApplication(&application))
}

// findNote loads the {event} in the route. It 404s unless the event is a note on
// the {application} in the route, which the current user owns: other events are
// a read-only record, and checking the parent stops IDs being swapped in the URL.
func findNote(r *web.Request) (models.ApplicationEvent, error) {
	application, err := findApplication(r)
	if err != nil {
		return models.ApplicationEvent{}, err
	}

	note, err := model.FromRoute[models.ApplicationEvent](r, "event")
	if err != nil {
		return note, err
	}
	if note.ApplicationID != application.ID || note.Type != models.EventNote {
		return note, auth.DenyAsNotFound()
	}

	return note, nil
}
