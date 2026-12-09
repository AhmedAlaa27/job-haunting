package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createGoogleConnectionsTable stores Calendar access, separate from Google sign-in
// (DESIGN.md §4.5): one row per user, removed on disconnect.
func createGoogleConnectionsTable(ctx context.Context) error {
	return schema.Create(ctx, "google_connections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("google_email")
		// Encrypted with APP_KEY (crypt.Encrypted[social.Token]): access + refresh token.
		table.Text("token")
		table.String("calendar_id").Nullable()
		table.Text("scopes")
		table.Timestamp("connected_at")
		table.Timestamps()
	})
}
