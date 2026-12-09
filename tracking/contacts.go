package tracking

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrAlreadyLinked means the contact is already on the application.
var ErrAlreadyLinked = errors.New("tracking: contact is already linked to this application")

// LinkContact puts a contact on an application in a role, and records it on the
// timeline. The event's title keeps the contact's name, so the history still reads
// correctly if the contact is deleted later.
func LinkContact(ctx context.Context, app *models.Application, contact *models.Contact, role models.ContactRole) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		linked, err := db.Table("application_contacts").
			WhereEq("application_id", app.ID).
			WhereEq("contact_id", contact.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if linked {
			return ErrAlreadyLinked
		}

		if err := model.AttachWith(ctx, app, "contacts", map[int64]db.Values{contact.ID: {"role": role}}); err != nil {
			return err
		}

		title := "Linked " + contact.Name + " as " + strings.ReplaceAll(string(role), "_", " ")
		event := models.ApplicationEvent{
			ApplicationID: app.ID,
			Type:          models.EventContactLinked,
			Title:         &title,
			OccurredAt:    date.Now(ctx),
		}
		if err := model.Create(ctx, &event); err != nil {
			return err
		}

		return touch(ctx, app.ID)
	})
}

// UnlinkContact takes a contact off an application. It reports whether the contact
// was linked. The earlier "linked" event stays on the timeline as history.
func UnlinkContact(ctx context.Context, app *models.Application, contact *models.Contact) (bool, error) {
	var removed int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if removed, err = model.Detach(ctx, app, "contacts", contact.ID); err != nil || removed == 0 {
			return err
		}

		return touch(ctx, app.ID)
	})

	return removed > 0, err
}
