package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApplicationEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "application_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.Enum("type", "created", "status_change", "note", "interview", "reminder", "contact_linked")
		table.String("from_status").Nullable()
		table.String("to_status").Nullable()
		table.String("title").Nullable()
		table.Text("body").Nullable()
		table.Timestamp("occurred_at")
		// The timeline is append-only, so there is no updated_at.
		table.Timestamp("created_at").Nullable()

		table.Index("application_id", "occurred_at")
	})
}
