package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApplicationContactsTable(ctx context.Context) error {
	return schema.Create(ctx, "application_contacts", func(table *schema.Blueprint) {
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Constrained().CascadeOnDelete()
		table.Enum("role", "recruiter", "hiring_manager", "referrer", "interviewer", "other")

		// A contact is linked to an application at most once.
		table.Primary("application_id", "contact_id")
		table.Index("contact_id")
	})
}
