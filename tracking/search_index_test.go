package tracking_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tracking"
)

// search returns "kind:title" for each hit, best first.
func (b board) search(t *testing.T, query string) []string {
	t.Helper()
	results, err := tracking.Search(b.client.Context(), b.user.ID, query)
	if err != nil {
		t.Fatalf("Search(%q): %v", query, err)
	}
	hits := make([]string, len(results))
	for i, r := range results {
		hits[i] = string(r.Kind) + ":" + r.Title
	}

	return hits
}

func TestSearchMatchesWordPrefixes(t *testing.T) {
	b := newBoard(t)
	b.add(t, "Backend Engineer", models.StatusSaved)

	assertTitles(t, b.search(t, "eng"), "application:Backend Engineer")
	assertTitles(t, b.search(t, "BACK eng"), "application:Backend Engineer")
	assertTitles(t, b.search(t, "frontend"))
}

func TestSearchOnlyFindsTheUsersOwnDocuments(t *testing.T) {
	mine := newBoard(t)
	mine.add(t, "Backend Engineer", models.StatusSaved)
	theirs := board{client: mine.client, user: mine.client.Create(factories.User)}
	theirs.company = mine.client.Create(factories.Company.For("user", theirs.user))
	theirs.add(t, "Backend Developer", models.StatusSaved)

	assertTitles(t, mine.search(t, "backend"), "application:Backend Engineer")
}

func TestSearchTreatsOperatorsAndQuotesAsText(t *testing.T) {
	b := newBoard(t)
	b.add(t, "Backend Engineer", models.StatusSaved)

	for _, query := range []string{`"`, `back" OR`, `NEAR(`, `*`, `-`, `back AND`, `   `} {
		if _, err := tracking.Search(b.client.Context(), b.user.ID, query); err != nil {
			t.Errorf("Search(%q) failed: %v", query, err)
		}
	}
}

func TestATitleMatchRanksAboveABodyMatch(t *testing.T) {
	b := newBoard(t)
	inBody := b.add(t, "Platform Engineer", models.StatusSaved)
	ctx := b.client.Context()
	if err := model.Update(ctx, &inBody, db.Values{"job_description": "Work on our golang services."}); err != nil {
		t.Fatal(err)
	}
	if err := tracking.IndexApplication(ctx, &inBody); err != nil {
		t.Fatal(err)
	}
	b.add(t, "Golang Developer", models.StatusSaved)

	assertTitles(t, b.search(t, "golang"), "application:Golang Developer", "application:Platform Engineer")
}

func TestRenamingACompanyReindexesItsApplicationsAndContacts(t *testing.T) {
	b := newBoard(t)
	b.add(t, "Designer", models.StatusSaved)
	b.client.Create(factories.Contact.For("user", b.user).For("company", b.company).
		State(func(_ *factory.Faker, c *models.Contact) { c.Name = "Jane Doe" }))

	ctx := b.client.Context()
	if err := model.Update(ctx, &b.company, db.Values{"name": "Globex"}); err != nil {
		t.Fatal(err)
	}
	if err := tracking.IndexCompany(ctx, &b.company); err != nil {
		t.Fatal(err)
	}

	assertTitles(t, b.search(t, "globex"), "company:Globex", "application:Designer", "contact:Jane Doe")
}

func TestNotesAreIndexedAndRemovedWithTheirApplication(t *testing.T) {
	b := newBoard(t)
	app := b.add(t, "Designer", models.StatusSaved)
	ctx := b.client.Context()
	note, err := tracking.AddNote(ctx, &app, "Portfolio review on Monday", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.search(t, "portfolio"), "note:Designer")

	if err := tracking.UpdateNote(ctx, &note, "Whiteboard session", note.OccurredAt); err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.search(t, "portfolio"))
	assertTitles(t, b.search(t, "whiteboard"), "note:Designer")

	if err := tracking.UnindexApplication(ctx, app.ID); err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.search(t, "whiteboard"))
	assertTitles(t, b.search(t, "designer"))
}

func TestRebuildIndexesRowsWrittenOutsideTracking(t *testing.T) {
	b := newBoard(t)
	// Factories insert rows directly, without indexing them.
	b.client.Create(factories.Contact.For("user", b.user).
		State(func(_ *factory.Faker, c *models.Contact) { c.Name = "Jane Doe" }))
	assertTitles(t, b.search(t, "jane"))

	if _, err := tracking.RebuildSearchIndex(b.client.Context()); err != nil {
		t.Fatal(err)
	}

	assertTitles(t, b.search(t, "jane"), "contact:Jane Doe")
}
