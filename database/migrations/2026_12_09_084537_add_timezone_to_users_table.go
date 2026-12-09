package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTimezoneToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		// An IANA name. Times are stored in UTC and shown in this zone.
		table.String("timezone").Default("Africa/Cairo")
	})
}
