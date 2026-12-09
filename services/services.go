package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// Calendar talks to Google Calendar. Nil when Google credentials aren't set.
	Calendar *GoogleCalendar
	// AppURL is APP_URL, for links back to the app in calendar events.
	AppURL string
}

func New(env *config.Env, app *laravel.App) Services {
	s := Services{AppURL: app.Config().App.URL}
	if google := app.Config().Social.Google; google != nil {
		s.Calendar = &GoogleCalendar{clientID: google.ClientID, clientSecret: google.ClientSecret}
	}

	return s
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
