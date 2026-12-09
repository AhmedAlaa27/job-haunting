package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCompaniesTable(ctx context.Context) error {
	return schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("website").Length(2048).Nullable()
		table.String("location").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Unique("user_id", "name")
	})
}
