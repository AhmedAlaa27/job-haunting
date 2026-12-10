// Package backups lets the owner download a copy of the database (DESIGN.md §17.5).
// Railway's Free plan has no volume backups, so this is how a copy leaves the server.
package backups

import (
	"bytes"
	"os"
	"path/filepath"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Show sends a consistent snapshot of the whole SQLite database as a download.
//
// ponytail: exports every table, which is right only because this is a single-user
// app (registration closes after the first account). A multi-user app would need a
// per-user export instead.
func Show(r *web.Request) *web.Response {
	dir, err := os.MkdirTemp("", "backup-*")
	if err != nil {
		return web.Fail(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "backup.sqlite")

	// VACUUM INTO writes a compact, consistent copy while the app keeps running, and
	// includes changes still in the WAL file. It can't run inside a transaction.
	if _, err := db.Exec(r, "VACUUM INTO ?", path); err != nil {
		return web.Fail(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return web.Fail(err)
	}

	name := "job-hunting-" + date.Now(r).UTC().Format("2006-01-02-1504") + ".sqlite"

	return web.Attachment(name, bytes.NewReader(data))
}
