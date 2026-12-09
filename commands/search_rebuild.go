package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/tracking"
)

// SearchRebuild refills the full-text index from the database (DESIGN.md §10).
type SearchRebuild struct{}

func (*SearchRebuild) Name() string { return "search:rebuild" }
func (*SearchRebuild) Description() string {
	return "Rebuild the search index from companies, applications, contacts and notes"
}

func (*SearchRebuild) Run(ctx context.Context, c *console.Console) error {
	count, err := tracking.RebuildSearchIndex(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Indexed %d documents.", count))

	return nil
}
