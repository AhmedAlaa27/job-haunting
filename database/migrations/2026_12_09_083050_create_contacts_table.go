package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactsTable(ctx context.Context) error {
	return schema.Create(ctx, "contacts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("company_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.String("job_title").Nullable()
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("linkedin_url").Length(2048).Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
