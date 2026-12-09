package tracking

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNotANote stops edits to timeline events other than notes: the rest of the
// timeline is a record of what happened, so it is append-only (DESIGN.md §7.1).
var ErrNotANote = errors.New("tracking: only notes can be edited or deleted")

// AddNote adds a note to the application's timeline. occurredAt may be in the past,
// to record something that happened earlier.
func AddNote(ctx context.Context, app *models.Application, body string, occurredAt time.Time) (models.ApplicationEvent, error) {
	note := models.ApplicationEvent{
		ApplicationID: app.ID,
		Type:          models.EventNote,
		Body:          &body,
		OccurredAt:    occurredAt,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &note); err != nil {
			return err
		}
		if err := indexNote(ctx, &note); err != nil {
			return err
		}

		return touch(ctx, app.ID)
	})

	return note, err
}

func UpdateNote(ctx context.Context, note *models.ApplicationEvent, body string, occurredAt time.Time) error {
	if note.Type != models.EventNote {
		return ErrNotANote
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, note, db.Values{"body": body, "occurred_at": occurredAt}); err != nil {
			return err
		}
		if err := indexNote(ctx, note); err != nil {
			return err
		}

		return touch(ctx, note.ApplicationID)
	})
}

func DeleteNote(ctx context.Context, note *models.ApplicationEvent) error {
	if note.Type != models.EventNote {
		return ErrNotANote
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, note); err != nil {
			return err
		}
		if err := Unindex(ctx, KindNote, note.ID); err != nil {
			return err
		}

		return touch(ctx, note.ApplicationID)
	})
}

// touch marks the application as active now, so the list's "last activity" and
// "last update" sort include timeline changes.
func touch(ctx context.Context, applicationID int64) error {
	_, err := db.Table("applications").WhereEq("id", applicationID).Update(ctx, db.Values{"updated_at": date.Now(ctx)})

	return err
}
