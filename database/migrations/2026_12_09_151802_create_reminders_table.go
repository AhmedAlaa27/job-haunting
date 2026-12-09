package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRemindersTable(ctx context.Context) error {
	return schema.Create(ctx, "reminders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.Enum("kind", "interview", "follow_up", "deadline", "other")
		table.String("title")
		table.Text("notes").Nullable()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Integer("remind_minutes_before").Default(30)
		table.String("google_event_id").Nullable()
		table.Enum("sync_status", "local_only", "pending", "synced", "failed", "deleting")
		table.Text("last_error").Nullable()
		table.Timestamp("synced_at").Nullable()
		table.Timestamps()

		table.Index("application_id", "starts_at")
	})
}
