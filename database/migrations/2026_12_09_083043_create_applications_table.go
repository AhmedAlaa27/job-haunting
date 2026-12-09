package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApplicationsTable(ctx context.Context) error {
	return schema.Create(ctx, "applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Restrict: deleting a company must never silently delete its applications.
		table.ForeignID("company_id").Constrained().RestrictOnDelete()
		table.String("title")
		table.String("job_url").Length(2048).Nullable()
		table.Enum("source", "linkedin", "referral", "company_site", "job_board", "recruiter", "other")
		table.String("location").Nullable()
		table.Enum("work_mode", "onsite", "hybrid", "remote").Nullable()
		table.Enum("employment_type", "full_time", "part_time", "contract", "internship").Nullable()
		table.Integer("salary_min").Nullable()
		table.Integer("salary_max").Nullable()
		table.Char("salary_currency").Length(3).Nullable()
		table.Enum("salary_period", "month", "year").Nullable()
		table.Enum("status", "saved", "applied", "screening", "interview", "offer", "rejected", "ghosted")
		table.Timestamp("status_changed_at")
		table.Integer("position").Default(0)
		table.Date("applied_at").Nullable()
		table.String("resume_version").Nullable()
		table.Text("job_description").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "status", "position")
		table.Index("company_id")
		table.Index("archived_at")
	})
}
