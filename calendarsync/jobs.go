package calendarsync

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

// retries: temporary Google errors (rate limits, outages) are retried with backoff.
var retries = queue.Options{
	Tries:   5,
	Backoff: []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute, 30 * time.Minute},
}

// SyncReminder creates or updates a reminder's event in the "Job Hunt" calendar.
type SyncReminder struct {
	ReminderID int64
}

func (SyncReminder) JobOptions() queue.Options { return retries }

func (j SyncReminder) Handle(ctx context.Context) error {
	reminder, err := model.Query[models.Reminder]().With("application").Find(ctx, j.ReminderID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && reminder.SyncStatus == models.SyncDeleting) {
		return nil // deleted meanwhile: nothing to sync
	}
	if err != nil {
		return err
	}
	app := reminder.Application

	conn, err := model.Query[models.GoogleConnection]().WhereEq("user_id", app.UserID).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Update(ctx, &reminder, db.Values{"sync_status": models.SyncLocalOnly})
	}
	if err != nil {
		return err
	}
	owner, err := model.Query[models.User]().Find(ctx, app.UserID)
	if err != nil {
		return err
	}

	eventID, err := pushEvent(ctx, &conn, &reminder, &owner)
	if err != nil {
		return fail(ctx, &reminder, err)
	}

	return model.Update(ctx, &reminder, db.Values{
		"google_event_id": eventID,
		"sync_status":     models.SyncSynced,
		"synced_at":       date.Now(ctx),
		"last_error":      nil,
	})
}

// pushEvent inserts the event, or patches the one already in Google. If Google says
// the event or the whole calendar is gone (the user deleted it), it recreates it.
func pushEvent(ctx context.Context, conn *models.GoogleConnection, reminder *models.Reminder, owner *models.User) (string, error) {
	cal := services.From(ctx).Calendar
	access, err := freshAccess(ctx, conn)
	if err != nil {
		return "", err
	}
	calendarID, err := ensureCalendar(ctx, conn, owner.Timezone)
	if err != nil {
		return "", err
	}
	event := eventFor(ctx, reminder, owner)

	if reminder.GoogleEventID != nil {
		err := cal.PatchEvent(ctx, access, calendarID, *reminder.GoogleEventID, event)
		if !services.IsGone(err) {
			return *reminder.GoogleEventID, err
		}
	}

	id, err := cal.InsertEvent(ctx, access, calendarID, event)
	if services.IsGone(err) {
		// The calendar itself was deleted in Google: make a new one and try once more.
		if err := model.Update(ctx, conn, db.Values{"calendar_id": nil}); err != nil {
			return "", err
		}
		if calendarID, err = ensureCalendar(ctx, conn, owner.Timezone); err != nil {
			return "", err
		}
		id, err = cal.InsertEvent(ctx, access, calendarID, event)
	}

	return id, err
}

// DeleteReminderEvent removes a reminder's event from Google, then the reminder.
type DeleteReminderEvent struct {
	ReminderID int64
}

func (DeleteReminderEvent) JobOptions() queue.Options { return retries }

func (j DeleteReminderEvent) Handle(ctx context.Context) error {
	reminder, err := model.Query[models.Reminder]().With("application").Find(ctx, j.ReminderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	conn, err := model.Query[models.GoogleConnection]().WhereEq("user_id", reminder.Application.UserID).First(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// With no connection or no calendar any more, there's nothing left in Google to delete.
	if err == nil && conn.CalendarID != nil && reminder.GoogleEventID != nil {
		access, err := freshAccess(ctx, &conn)
		if err != nil {
			return fail(ctx, &reminder, err)
		}
		err = services.From(ctx).Calendar.DeleteEvent(ctx, access, *conn.CalendarID, *reminder.GoogleEventID)
		if err != nil && !services.IsGone(err) {
			return fail(ctx, &reminder, err)
		}
	}

	return model.Delete(ctx, &reminder)
}

// fail records the error on the reminder for the UI, and returns it so the queue
// retries the job. The status stays "deleting" for a failed delete.
func fail(ctx context.Context, reminder *models.Reminder, cause error) error {
	values := db.Values{"last_error": cause.Error()}
	if reminder.SyncStatus != models.SyncDeleting {
		values["sync_status"] = models.SyncFailed
	}
	if err := model.Update(ctx, reminder, values); err != nil {
		return errors.Join(cause, err)
	}

	return cause
}

// freshAccess returns a valid access token, saving it when it had to be refreshed.
func freshAccess(ctx context.Context, conn *models.GoogleConnection) (string, error) {
	token, refreshed, err := services.From(ctx).Calendar.Fresh(ctx, conn.Token.Value)
	if err != nil {
		return "", err
	}
	if refreshed {
		if err := model.Update(ctx, conn, db.Values{"token": token}); err != nil {
			return "", err
		}
	}

	return token.Access, nil
}

// ensureCalendar returns the "Job Hunt" calendar's ID, creating it first if needed.
func ensureCalendar(ctx context.Context, conn *models.GoogleConnection, timeZone string) (string, error) {
	if conn.CalendarID != nil {
		return *conn.CalendarID, nil
	}

	access, err := freshAccess(ctx, conn)
	if err != nil {
		return "", err
	}
	id, err := services.From(ctx).Calendar.CreateCalendar(ctx, access, CalendarName, timeZone)
	if err != nil {
		return "", err
	}

	return id, model.Update(ctx, conn, db.Values{"calendar_id": id})
}

// eventFor builds the Google event: the reminder's title, its notes plus a link
// back to the application, and a popup before it starts (DESIGN.md §9.3).
func eventFor(ctx context.Context, reminder *models.Reminder, owner *models.User) services.CalendarEvent {
	app := reminder.Application
	description := services.From(ctx).AppURL + "/applications/" + strconv.FormatInt(app.ID, 10)
	if reminder.Notes != nil {
		description = *reminder.Notes + "\n\n" + description
	}

	return services.CalendarEvent{
		Summary:       reminder.Title,
		Description:   description,
		Start:         reminder.StartsAt,
		End:           reminder.EndsAt,
		TimeZone:      owner.Timezone,
		RemindMinutes: int(reminder.RemindMinutesBefore),
	}
}
