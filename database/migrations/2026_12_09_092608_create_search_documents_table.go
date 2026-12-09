package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createSearchDocumentsTable creates the full-text index (DESIGN.md §10). The schema
// builder has no FTS5 support, so this is raw SQL. UNINDEXED columns are stored with
// each row but not searched; only title and body are.
func createSearchDocumentsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE VIRTUAL TABLE search_documents USING fts5(
		kind UNINDEXED,
		ref_id UNINDEXED,
		user_id UNINDEXED,
		parent_id UNINDEXED,
		title,
		body,
		tokenize = 'unicode61 remove_diacritics 2'
	)`)

	return err
}
