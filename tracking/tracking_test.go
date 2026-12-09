package tracking_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tracking"
)

// board holds one user's company, so each test can add applications to it.
type board struct {
	client  *laraveltest.Client
	user    models.User
	company models.Company
}

func newBoard(t *testing.T) board {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company.For("user", user))

	return board{client: client, user: user, company: company}
}

// add creates an application through tracking, as the create form does.
func (b board) add(t *testing.T, title string, status models.Status) models.Application {
	t.Helper()
	app := models.Application{
		UserID:    b.user.ID,
		CompanyID: b.company.ID,
		Title:     title,
		Source:    models.SourceLinkedIn,
		Status:    status,
	}
	if err := tracking.CreateApplication(b.client.Context(), &app); err != nil {
		t.Fatal(err)
	}

	return app
}

// column returns the titles in a status column, top first.
func (b board) column(t *testing.T, status models.Status) []string {
	t.Helper()
	titles, err := model.Query[models.Application]().
		WhereEq("user_id", b.user.ID).
		WhereEq("status", status).
		WhereNull("archived_at").
		OrderBy("position").
		Pluck[string](b.client.Context(), "title")
	if err != nil {
		t.Fatal(err)
	}

	return titles
}

func (b board) events(t *testing.T, app models.Application) []models.ApplicationEvent {
	t.Helper()
	events, err := model.Query[models.ApplicationEvent]().
		WhereEq("application_id", app.ID).
		OrderBy("id").
		Get(b.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return events
}

func assertTitles(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("column = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("column = %v, want %v", got, want)
		}
	}
}

func TestCreatingRecordsACreatedEventAndGoesOnTop(t *testing.T) {
	b := newBoard(t)
	b.add(t, "First", models.StatusSaved)
	second := b.add(t, "Second", models.StatusSaved)

	assertTitles(t, b.column(t, models.StatusSaved), "Second", "First")

	events := b.events(t, second)
	if len(events) != 1 || events[0].Type != models.EventCreated || *events[0].ToStatus != models.StatusSaved {
		t.Fatalf("events = %+v, want one created event to saved", events)
	}
}

func TestChangingStatusRecordsExactlyOneEvent(t *testing.T) {
	b := newBoard(t)
	app := b.add(t, "Job", models.StatusSaved)

	if err := tracking.MoveApplication(b.client.Context(), &app, models.StatusInterview, 0); err != nil {
		t.Fatal(err)
	}

	events := b.events(t, app)
	if len(events) != 2 {
		t.Fatalf("got %d events, want created + one status change", len(events))
	}
	move := events[1]
	if move.Type != models.EventStatusChange || *move.FromStatus != models.StatusSaved || *move.ToStatus != models.StatusInterview {
		t.Errorf("event = %+v, want saved → interview", move)
	}
	assertTitles(t, b.column(t, models.StatusInterview), "Job")
	assertTitles(t, b.column(t, models.StatusSaved))
}

func TestReorderingWithinAColumnRecordsNoEvent(t *testing.T) {
	b := newBoard(t)
	b.add(t, "A", models.StatusSaved)
	app := b.add(t, "B", models.StatusSaved) // B is on top

	if err := tracking.MoveApplication(b.client.Context(), &app, models.StatusSaved, 1); err != nil {
		t.Fatal(err)
	}

	assertTitles(t, b.column(t, models.StatusSaved), "A", "B")
	if n := len(b.events(t, app)); n != 1 {
		t.Errorf("got %d events, want only the created event", n)
	}
}

func TestMovingIntoAColumnRenumbersIt(t *testing.T) {
	b := newBoard(t)
	b.add(t, "C", models.StatusApplied)
	b.add(t, "B", models.StatusApplied)
	b.add(t, "A", models.StatusApplied) // column: A, B, C
	app := b.add(t, "New", models.StatusSaved)

	if err := tracking.MoveApplication(b.client.Context(), &app, models.StatusApplied, 1); err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.column(t, models.StatusApplied), "A", "New", "B", "C")

	// A position past the end lands at the bottom.
	if err := tracking.MoveApplication(b.client.Context(), &app, models.StatusApplied, 99); err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.column(t, models.StatusApplied), "A", "B", "C", "New")
}

func TestMovingToAppliedFillsTodayInTheUsersTimezone(t *testing.T) {
	b := newBoard(t) // the user's timezone defaults to Africa/Cairo (UTC+2)
	// 23:30 UTC on 9 December is already 10 December in Cairo.
	b.client.TravelTo(time.Date(2026, time.December, 9, 23, 30, 0, 0, time.UTC))
	app := b.add(t, "Job", models.StatusSaved)

	if err := tracking.MoveApplication(b.client.Context(), &app, models.StatusApplied, 0); err != nil {
		t.Fatal(err)
	}

	saved, err := model.Query[models.Application]().Find(b.client.Context(), app.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := date.Of(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC)); saved.AppliedAt == nil || *saved.AppliedAt != want {
		t.Errorf("applied_at = %v, want %v", saved.AppliedAt, want)
	}
}

func TestMovingToAppliedKeepsAnExistingDate(t *testing.T) {
	b := newBoard(t)
	earlier := date.Of(time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC))
	app := b.client.Create(factories.Application.For("user", b.user).For("company", b.company).
		State(func(_ *factory.Faker, a *models.Application) { a.AppliedAt = &earlier }))

	if err := tracking.MoveApplication(b.client.Context(), &app, models.StatusApplied, 0); err != nil {
		t.Fatal(err)
	}

	if *app.AppliedAt != earlier {
		t.Errorf("applied_at = %v, want %v", *app.AppliedAt, earlier)
	}
}

func TestUnarchivingReturnsToTheTop(t *testing.T) {
	b := newBoard(t)
	app := b.add(t, "Old", models.StatusSaved)
	b.add(t, "Newer", models.StatusSaved)

	ctx := b.client.Context()
	if err := tracking.Archive(ctx, &app); err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.column(t, models.StatusSaved), "Newer")

	if err := tracking.Unarchive(ctx, &app); err != nil {
		t.Fatal(err)
	}
	assertTitles(t, b.column(t, models.StatusSaved), "Old", "Newer")
}

func TestOnlyNotesCanBeEditedOrDeleted(t *testing.T) {
	b := newBoard(t)
	app := b.add(t, "Job", models.StatusSaved)
	created := b.events(t, app)[0]

	ctx := b.client.Context()
	if err := tracking.UpdateNote(ctx, &created, "rewritten", created.OccurredAt); !errors.Is(err, tracking.ErrNotANote) {
		t.Errorf("UpdateNote on a created event: err = %v, want ErrNotANote", err)
	}
	if err := tracking.DeleteNote(ctx, &created); !errors.Is(err, tracking.ErrNotANote) {
		t.Errorf("DeleteNote on a created event: err = %v, want ErrNotANote", err)
	}
}

func TestLinkingAContactRecordsOneEvent(t *testing.T) {
	b := newBoard(t)
	app := b.add(t, "Job", models.StatusSaved)
	contact := b.client.Create(factories.Contact.For("user", b.user).
		State(func(_ *factory.Faker, c *models.Contact) { c.Name = "Jane Doe" }))

	ctx := b.client.Context()
	if err := tracking.LinkContact(ctx, &app, &contact, models.RoleHiringManager); err != nil {
		t.Fatal(err)
	}
	if err := tracking.LinkContact(ctx, &app, &contact, models.RoleRecruiter); !errors.Is(err, tracking.ErrAlreadyLinked) {
		t.Errorf("second link: err = %v, want ErrAlreadyLinked", err)
	}

	events := b.events(t, app)
	if len(events) != 2 || events[1].Type != models.EventContactLinked || *events[1].Title != "Linked Jane Doe as hiring manager" {
		t.Fatalf("events = %+v, want created + one contact_linked", events)
	}
}
