// Package tracking owns every change to an application's pipeline state: its status,
// its place on the board, its archive flag and its timeline (DESIGN.md §8.4).
// Each function runs in one database transaction, so the timeline never drifts
// from the application it describes.
package tracking

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateApplication inserts a new application at the top of its status column and
// records a "created" event. The caller fills in the fields, including Status.
func CreateApplication(ctx context.Context, app *models.Application) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		appliedAt, err := appliedAtFor(ctx, app, app.Status)
		if err != nil {
			return err
		}
		app.StatusChangedAt = now
		app.AppliedAt = appliedAt

		if err := model.Create(ctx, app); err != nil {
			return err
		}

		event := models.ApplicationEvent{
			ApplicationID: app.ID,
			Type:          models.EventCreated,
			ToStatus:      &app.Status,
			OccurredAt:    now,
		}
		if err := model.Create(ctx, &event); err != nil {
			return err
		}
		if err := IndexApplication(ctx, app); err != nil {
			return err
		}

		return placeInColumn(ctx, app, 0)
	})
}

// MoveApplication puts the application at position (0 is the top) in the column of
// status to. Changing column records exactly one "status_change" event (DESIGN.md §8.2);
// reordering within the same column records nothing.
func MoveApplication(ctx context.Context, app *models.Application, to models.Status, position int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if app.Status != to {
			from := app.Status
			now := date.Now(ctx)
			appliedAt, err := appliedAtFor(ctx, app, to)
			if err != nil {
				return err
			}

			// model.Update writes only values that differ from app's fields, then
			// copies them onto app, so app must not be changed before this call.
			err = model.Update(ctx, app, db.Values{
				"status":            to,
				"status_changed_at": now,
				"applied_at":        appliedAt,
			})
			if err != nil {
				return err
			}

			event := models.ApplicationEvent{
				ApplicationID: app.ID,
				Type:          models.EventStatusChange,
				FromStatus:    &from,
				ToStatus:      &to,
				OccurredAt:    now,
			}
			if err := model.Create(ctx, &event); err != nil {
				return err
			}
		}

		return placeInColumn(ctx, app, position)
	})
}

// Archive hides the application from the board and the default list.
func Archive(ctx context.Context, app *models.Application) error {
	return model.Update(ctx, app, db.Values{"archived_at": date.Now(ctx)})
}

// Unarchive brings the application back, at the top of its column.
func Unarchive(ctx context.Context, app *models.Application) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, app, db.Values{"archived_at": nil}); err != nil {
			return err
		}

		return placeInColumn(ctx, app, 0)
	})
}

// appliedAtFor returns the applied_at an application should have once its status
// is status: today, in the owner's timezone, when it becomes applied with no date
// yet (DESIGN.md §8.2), and otherwise the date it already has.
func appliedAtFor(ctx context.Context, app *models.Application, status models.Status) (*date.Date, error) {
	if status != models.StatusApplied || app.AppliedAt != nil {
		return app.AppliedAt, nil
	}

	owner, err := model.Query[models.User]().Find(ctx, app.UserID)
	if err != nil {
		return nil, err
	}

	return new(date.TodayIn(ctx, owner.Location())), nil
}

// placeInColumn moves app to index position among the visible (not archived) cards
// of its column, then renumbers the column 0, 1, 2... (DESIGN.md §8.3).
//
// ponytail: rewrites every position in the column, one UPDATE per card; fine for a
// personal board, switch to gap-based positions if a column ever holds thousands.
func placeInColumn(ctx context.Context, app *models.Application, position int) error {
	ids, err := model.Query[models.Application]().
		WhereEq("user_id", app.UserID).
		WhereEq("status", app.Status).
		WhereNull("archived_at").
		WhereNe("id", app.ID).
		OrderBy("position").
		OrderBy("id").
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	position = min(max(position, 0), len(ids))
	ids = slices.Insert(ids, position, app.ID)

	for i, id := range ids {
		// db.Table, not model.Query: reordering must not bump each card's updated_at,
		// which the list shows as "last activity".
		if _, err := db.Table("applications").WhereEq("id", id).Update(ctx, db.Values{"position": i}); err != nil {
			return err
		}
	}
	app.Position = int64(position)

	return nil
}
