package models

import "time"

type EventType string

const (
	EventCreated       EventType = "created"
	EventStatusChange  EventType = "status_change"
	EventNote          EventType = "note"
	EventInterview     EventType = "interview"
	EventReminder      EventType = "reminder"
	EventContactLinked EventType = "contact_linked"
)

// ApplicationEvent is one entry in an application's append-only timeline.
type ApplicationEvent struct {
	ID            int64     `json:"id"`
	ApplicationID int64     `json:"application_id"`
	Type          EventType `json:"type"`
	FromStatus    *Status   `json:"from_status"`
	ToStatus      *Status   `json:"to_status"`
	Title         *string   `json:"title"`
	Body          *string   `json:"body"`
	OccurredAt    time.Time `json:"occurred_at"`
	CreatedAt     time.Time `json:"created_at"`
}
