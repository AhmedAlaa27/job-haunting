package tracking

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Kind says what a search_documents row describes (DESIGN.md §10).
type Kind string

const (
	KindApplication Kind = "application"
	KindCompany     Kind = "company"
	KindContact     Kind = "contact"
	KindNote        Kind = "note"
)

// Result is one search hit. ParentID is the application a note belongs to.
type Result struct {
	Kind     Kind   `json:"kind"`
	RefID    int64  `json:"ref_id"`
	ParentID *int64 `json:"parent_id"`
	Title    string `json:"title"`
	// Snippet is part of the body around the match. Matched words are wrapped in
	// \x02 and \x03, which the page turns into highlights; it is never parsed as HTML.
	Snippet string `json:"snippet"`
}

// Search finds the user's documents that contain every word of query, each as a
// prefix (so "eng" finds "engineer"), best matches first. A title match counts ten
// times more than a body match.
func Search(ctx context.Context, userID int64, query string) ([]Result, error) {
	match := matchQuery(query)
	if match == "" {
		return nil, nil
	}

	return db.Select[Result](ctx, `
		SELECT kind, ref_id, parent_id, title,
			snippet(search_documents, 5, char(2), char(3), '…', 16) AS snippet
		FROM search_documents
		WHERE search_documents MATCH ? AND user_id = ?
		ORDER BY bm25(search_documents, 0, 0, 0, 0, 10.0, 1.0)
		LIMIT 50`, match, userID)
}

// matchQuery turns what the user typed into an FTS5 query: each word becomes a
// quoted prefix term ("word"*), and all must match. Splitting on everything that
// isn't a letter or digit mirrors the tokenizer, and it drops quotes and FTS5
// operators, so no input can break the query's syntax.
func matchQuery(query string) string {
	words := strings.FieldsFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	terms := make([]string, len(words))
	for i, word := range words {
		terms[i] = `"` + word + `"*`
	}

	return strings.Join(terms, " ")
}

// FirstOrCreateCompany finds the user's company by name, ignoring case, or creates
// and indexes it. Forms use it to let a company be picked or typed in as new.
func FirstOrCreateCompany(ctx context.Context, userID int64, name string) (models.Company, error) {
	company, err := model.Query[models.Company]().
		WhereEq("user_id", userID).
		WhereRaw("lower(name) = lower(?)", name).
		First(ctx)
	if !errors.Is(err, sql.ErrNoRows) {
		return company, err
	}

	company = models.Company{UserID: userID, Name: name}
	if err := model.Create(ctx, &company); err != nil {
		return company, err
	}

	return company, put(ctx, KindCompany, company.ID, userID, nil, company.Name, companyBody(company))
}

// IndexApplication (re)writes an application's document. Its notes show the
// application's title, so they are updated too.
func IndexApplication(ctx context.Context, app *models.Application) error {
	company, err := model.Query[models.Company]().Find(ctx, app.CompanyID)
	if err != nil {
		return err
	}

	body := join(company.Name, deref(app.Location), deref(app.ResumeVersion), deref(app.JobDescription))
	if err := put(ctx, KindApplication, app.ID, app.UserID, nil, app.Title, body); err != nil {
		return err
	}

	_, err = db.Exec(ctx, `UPDATE search_documents SET title = ? WHERE kind = ? AND parent_id = ?`,
		app.Title, KindNote, app.ID)

	return err
}

// UnindexApplication removes an application and its notes from the index.
func UnindexApplication(ctx context.Context, applicationID int64) error {
	_, err := db.Exec(ctx, `DELETE FROM search_documents WHERE (kind = ? AND ref_id = ?) OR (kind = ? AND parent_id = ?)`,
		KindApplication, applicationID, KindNote, applicationID)

	return err
}

// IndexCompany (re)writes a company's document, and those of its applications and
// contacts, whose documents include the company's name.
func IndexCompany(ctx context.Context, company *models.Company) error {
	if err := put(ctx, KindCompany, company.ID, company.UserID, nil, company.Name, companyBody(*company)); err != nil {
		return err
	}

	apps, err := model.Query[models.Application]().WhereEq("company_id", company.ID).Get(ctx)
	if err != nil {
		return err
	}
	for i := range apps {
		if err := IndexApplication(ctx, &apps[i]); err != nil {
			return err
		}
	}

	return indexContactsWhere(ctx, "company_id", company.ID)
}

// DeleteCompany deletes a company that has no applications and removes it from
// the index. Its contacts lose their company (the foreign key sets it to NULL),
// so their documents are rewritten without the company's name.
func DeleteCompany(ctx context.Context, company *models.Company) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		contactIDs, err := model.Query[models.Contact]().WhereEq("company_id", company.ID).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}

		if err := model.Delete(ctx, company); err != nil {
			return err
		}
		if err := Unindex(ctx, KindCompany, company.ID); err != nil {
			return err
		}

		for _, id := range contactIDs {
			if err := indexContactsWhere(ctx, "id", id); err != nil {
				return err
			}
		}

		return nil
	})
}

// IndexContact (re)writes a contact's document.
func IndexContact(ctx context.Context, contact *models.Contact) error {
	companyName := ""
	if contact.CompanyID != nil {
		company, err := model.Query[models.Company]().Find(ctx, *contact.CompanyID)
		if err != nil {
			return err
		}
		companyName = company.Name
	}

	body := join(deref(contact.JobTitle), companyName, deref(contact.Email), deref(contact.Phone), deref(contact.Notes))

	return put(ctx, KindContact, contact.ID, contact.UserID, nil, contact.Name, body)
}

// Unindex removes one document.
func Unindex(ctx context.Context, kind Kind, id int64) error {
	_, err := db.Exec(ctx, `DELETE FROM search_documents WHERE kind = ? AND ref_id = ?`, kind, id)

	return err
}

// RebuildSearchIndex empties the index and fills it again from the tables, for when
// it has drifted (DESIGN.md §10). It returns how many documents it wrote.
func RebuildSearchIndex(ctx context.Context) (int, error) {
	count := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `DELETE FROM search_documents`); err != nil {
			return err
		}

		companies, err := model.Query[models.Company]().Get(ctx)
		if err != nil {
			return err
		}
		for _, c := range companies {
			if err := put(ctx, KindCompany, c.ID, c.UserID, nil, c.Name, companyBody(c)); err != nil {
				return err
			}
		}

		apps, err := model.Query[models.Application]().Get(ctx)
		if err != nil {
			return err
		}
		for i := range apps {
			if err := IndexApplication(ctx, &apps[i]); err != nil {
				return err
			}
		}

		contacts, err := model.Query[models.Contact]().Get(ctx)
		if err != nil {
			return err
		}
		for i := range contacts {
			if err := IndexContact(ctx, &contacts[i]); err != nil {
				return err
			}
		}

		notes, err := model.Query[models.ApplicationEvent]().WhereEq("type", models.EventNote).Get(ctx)
		if err != nil {
			return err
		}
		for i := range notes {
			if err := indexNote(ctx, &notes[i]); err != nil {
				return err
			}
		}

		count = len(companies) + len(apps) + len(contacts) + len(notes)

		return nil
	})

	return count, err
}

// indexNote (re)writes a note's document, titled with its application's title.
func indexNote(ctx context.Context, note *models.ApplicationEvent) error {
	app, err := model.Query[models.Application]().Find(ctx, note.ApplicationID)
	if err != nil {
		return err
	}

	return put(ctx, KindNote, note.ID, app.UserID, &app.ID, app.Title, deref(note.Body))
}

func indexContactsWhere(ctx context.Context, column string, value any) error {
	contacts, err := model.Query[models.Contact]().WhereEq(column, value).Get(ctx)
	if err != nil {
		return err
	}
	for i := range contacts {
		if err := IndexContact(ctx, &contacts[i]); err != nil {
			return err
		}
	}

	return nil
}

// put replaces a document. FTS5 tables have no unique keys, so it deletes any old
// row for the same kind and id before inserting.
func put(ctx context.Context, kind Kind, id, userID int64, parentID *int64, title, body string) error {
	if err := Unindex(ctx, kind, id); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `INSERT INTO search_documents (kind, ref_id, user_id, parent_id, title, body) VALUES (?, ?, ?, ?, ?, ?)`,
		kind, id, userID, parentID, title, body)

	return err
}

func companyBody(c models.Company) string {
	return join(deref(c.Website), deref(c.Location), deref(c.Notes))
}

// join puts the non-empty parts on separate lines.
func join(parts ...string) string {
	kept := parts[:0]
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}

	return strings.Join(kept, "\n")
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
