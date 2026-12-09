package models

import "time"

type ReminderKind string

const (
	ReminderInterview ReminderKind = "interview"
	ReminderFollowUp  ReminderKind = "follow_up"
	ReminderDeadline  ReminderKind = "deadline"
	ReminderOther     ReminderKind = "other"
)

var ReminderKinds = []ReminderKind{ReminderInterview, ReminderFollowUp, ReminderDeadline, ReminderOther}

// SyncStatus is where a reminder stands with Google Calendar (DESIGN.md §9.5).
type SyncStatus string

const (
	// SyncLocalOnly: the calendar isn't connected; the reminder lives only in the app.
	SyncLocalOnly SyncStatus = "local_only"
	SyncPending   SyncStatus = "pending"
	SyncSynced    SyncStatus = "synced"
	SyncFailed    SyncStatus = "failed"
	// SyncDeleting: the event is being removed from Google before the row is deleted.
	SyncDeleting SyncStatus = "deleting"
)

type Reminder struct {
	ID                  int64        `json:"id"`
	ApplicationID       int64        `json:"application_id"`
	Kind                ReminderKind `json:"kind"`
	Title               string       `json:"title"`
	Notes               *string      `json:"notes"`
	StartsAt            time.Time    `json:"starts_at"`
	EndsAt              time.Time    `json:"ends_at"`
	RemindMinutesBefore int64        `json:"remind_minutes_before"`
	GoogleEventID       *string      `json:"-"`
	SyncStatus          SyncStatus   `json:"sync_status"`
	LastError           *string      `json:"last_error"`
	SyncedAt            *time.Time   `json:"synced_at"`
	CreatedAt           time.Time    `json:"created_at"`
	UpdatedAt           time.Time    `json:"updated_at"`

	Application *Application `json:"application,omitzero" model:"belongs_to"`
}
