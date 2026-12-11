package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSourcesToApplicationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		// Change() replaces the whole column, so every allowed value is listed again.
		table.Enum("source",
			"linkedin", "wuzzuf", "forasna", "bayt", "indeed", "glassdoor", "gulftalent", "naukrigulf",
			"tanqeeb", "facebook", "referral", "recruiter", "company_site", "job_fair", "job_board", "other",
		).Change()
	})
}
