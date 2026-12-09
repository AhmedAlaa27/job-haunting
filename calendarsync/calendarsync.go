// Package calendarsync keeps reminders in the user's Google Calendar (DESIGN.md §9).
// Handlers and tracking only change rows and queue jobs; the jobs here talk to
// Google, so a slow or failing Google never slows the app down.
package calendarsync

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

// CalendarName is the secondary calendar the app creates and writes to (§9.1).
const CalendarName = "Job Hunt"

var (
	// ErrNoRefreshToken: Google granted access without a refresh token, so the
	// connection would stop working within the hour.
	ErrNoRefreshToken = errors.New("calendarsync: Google didn't grant offline access")
	// ErrScopeNotGranted: the user unticked the calendar permission on Google's screen.
	ErrScopeNotGranted = errors.New("calendarsync: the calendar permission wasn't granted")
)

// Connected reports whether the user has connected Google Calendar.
func Connected(ctx context.Context, userID int64) (bool, error) {
	return model.Query[models.GoogleConnection]().WhereEq("user_id", userID).Exists(ctx)
}

// Connect saves the token from a calendar connect, creates the "Job Hunt" calendar
// if needed, and queues every upcoming reminder to be synced.
func Connect(ctx context.Context, user *models.User, profile *social.Profile) error {
	if !slices.Contains(profile.Token.Scopes, services.CalendarScope) {
		return ErrScopeNotGranted
	}
	if profile.Token.Refresh == "" {
		return ErrNoRefreshToken
	}

	scopes := strings.Join(profile.Token.Scopes, " ")
	conn, err := model.Query[models.GoogleConnection]().WhereEq("user_id", user.ID).First(ctx)
	switch {
	case err == nil:
		// Reconnecting, possibly with another Google account: start a fresh calendar.
		err = model.Update(ctx, &conn, db.Values{
			"google_email": profile.Email,
			"token":        profile.Token,
			"scopes":       scopes,
			"calendar_id":  nil,
			"connected_at": date.Now(ctx),
		})
	case errors.Is(err, sql.ErrNoRows):
		conn = models.GoogleConnection{
			UserID:      user.ID,
			GoogleEmail: profile.Email,
			Token:       &crypt.Encrypted[social.Token]{Value: profile.Token},
			Scopes:      scopes,
			ConnectedAt: date.Now(ctx),
		}
		err = model.Create(ctx, &conn)
	}
	if err != nil {
		return err
	}

	// Create the calendar now, outside any transaction (SQLite would hold its write
	// lock during the HTTP call), and before queueing jobs, so two jobs can't race
	// to create it twice.
	if _, err := ensureCalendar(ctx, &conn, user.Timezone); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		return queueUpcoming(ctx, user.ID)
	})
}

// Disconnect forgets the calendar connection and asks Google to revoke it. Events
// already in the "Job Hunt" calendar stay there; reminders become app-only.
func Disconnect(ctx context.Context, userID int64) error {
	conn, err := model.Query[models.GoogleConnection]().WhereEq("user_id", userID).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, &conn); err != nil {
			return err
		}
		_, err := db.Table("reminders").
			WhereIn("application_id", db.Table("applications").Select("id").WhereEq("user_id", userID)).
			Update(ctx, db.Values{"sync_status": models.SyncLocalOnly, "google_event_id": nil, "last_error": nil})

		return err
	})
	if err != nil {
		return err
	}

	// Best effort: the connection is already gone here, and Google drops unused
	// grants eventually anyway.
	if cal := services.From(ctx).Calendar; cal != nil {
		_ = cal.Revoke(ctx, conn.Token.Value)
	}

	return nil
}

// Queue marks a reminder that was just saved for syncing and queues the job, or
// marks it app-only when the calendar isn't connected. Call it inside the write's
// transaction: the job is pushed only once the transaction commits.
func Queue(ctx context.Context, reminder *models.Reminder, userID int64) error {
	connected, err := Connected(ctx, userID)
	if err != nil {
		return err
	}

	status := models.SyncLocalOnly
	if connected {
		status = models.SyncPending
	}
	if err := model.Update(ctx, reminder, db.Values{"sync_status": status, "last_error": nil}); err != nil {
		return err
	}
	if !connected {
		return nil
	}

	_, err = queue.Dispatch(ctx, SyncReminder{ReminderID: reminder.ID})

	return err
}

// Remove deletes a reminder. If it has an event in Google, the row is kept as
// "deleting" until DeleteReminderEvent has removed the event (§9.5).
func Remove(ctx context.Context, reminder *models.Reminder, userID int64) error {
	connected, err := Connected(ctx, userID)
	if err != nil {
		return err
	}
	if reminder.GoogleEventID == nil || !connected {
		return model.Delete(ctx, reminder)
	}

	if err := model.Update(ctx, reminder, db.Values{"sync_status": models.SyncDeleting}); err != nil {
		return err
	}
	_, err = queue.Dispatch(ctx, DeleteReminderEvent{ReminderID: reminder.ID})

	return err
}

// queueUpcoming queues the user's reminders that haven't ended and aren't synced
// yet, for example after connecting the calendar.
func queueUpcoming(ctx context.Context, userID int64) error {
	reminders, err := model.Query[models.Reminder]().
		WhereIn("application_id", db.Table("applications").Select("id").WhereEq("user_id", userID)).
		Where("ends_at", ">=", date.Now(ctx)).
		WhereNe("sync_status", models.SyncDeleting).
		Get(ctx)
	if err != nil {
		return err
	}
	for i := range reminders {
		if err := Queue(ctx, &reminders[i], userID); err != nil {
			return err
		}
	}

	return nil
}
