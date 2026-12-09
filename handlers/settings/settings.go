package settings

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/calendarsync"
	"app/models"
)

type SettingsForm struct {
	Timezone string `json:"timezone"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Timezone, rule.Required, rule.Max(64), rule.Func(func(_ context.Context, field validation.Field) error {
			// "Local" would follow the server's zone, which isn't the user's.
			if _, err := time.LoadLocation(field.String()); err != nil || field.String() == "Local" {
				return field.Fail("Choose a timezone from the list.")
			}
			return nil
		})),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	// A plain nil (not a nil map, which encodes as {}) so the page receives null.
	var calendar any
	conn, err := model.Query[models.GoogleConnection]().WhereEq("user_id", user.ID).First(r)
	switch {
	case err == nil:
		calendar = map[string]any{
			"google_email":  conn.GoogleEmail,
			"calendar_name": calendarsync.CalendarName,
			"connected_at":  conn.ConnectedAt,
			"ready":         conn.CalendarID != nil,
		}
	case !errors.Is(err, sql.ErrNoRows):
		return web.Fail(err)
	}

	return inertia.Render("Settings", inertia.Props{
		"calendar":           calendar,
		"googleSignInLinked": user.ProviderID != nil,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{"timezone": form.Timezone}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Settings saved.")

	return web.RedirectRoute("settings.show")
}
