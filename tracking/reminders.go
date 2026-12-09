package tracking

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/calendarsync"
	"app/models"
)

// CreateReminder adds a reminder to an application, records it on the timeline as
// an interview or a reminder, and queues it for Google Calendar.
func CreateReminder(ctx context.Context, app *models.Application, reminder *models.Reminder) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		reminder.ApplicationID = app.ID
		reminder.SyncStatus = models.SyncLocalOnly
		if err := model.Create(ctx, reminder); err != nil {
			return err
		}

		kind := models.EventReminder
		if reminder.Kind == models.ReminderInterview {
			kind = models.EventInterview
		}
		event := models.ApplicationEvent{
			ApplicationID: app.ID,
			Type:          kind,
			Title:         &reminder.Title,
			OccurredAt:    date.Now(ctx),
		}
		if err := model.Create(ctx, &event); err != nil {
			return err
		}
		if err := touch(ctx, app.ID); err != nil {
			return err
		}

		return calendarsync.Queue(ctx, reminder, app.UserID)
	})
}

// UpdateReminder saves changed fields and queues the calendar event's update.
func UpdateReminder(ctx context.Context, app *models.Application, reminder *models.Reminder, values db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, reminder, values); err != nil {
			return err
		}

		return calendarsync.Queue(ctx, reminder, app.UserID)
	})
}

// DeleteReminder removes a reminder, and its calendar event in the background.
func DeleteReminder(ctx context.Context, app *models.Application, reminder *models.Reminder) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return calendarsync.Remove(ctx, reminder, app.UserID)
	})
}

// RetrySync queues a reminder whose sync failed for another attempt.
func RetrySync(ctx context.Context, app *models.Application, reminder *models.Reminder) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		return calendarsync.Queue(ctx, reminder, app.UserID)
	})
}
