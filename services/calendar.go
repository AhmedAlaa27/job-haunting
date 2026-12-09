package services

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

const calendarAPI = "https://www.googleapis.com/calendar/v3"

// CalendarScope lets the app create its own calendars and manage their events, and
// nothing else in the user's Google Calendar (DESIGN.md §9.1).
const CalendarScope = "https://www.googleapis.com/auth/calendar.app.created"

// ErrNoRefreshToken means the access token expired and Google never sent a refresh
// token, so the user must connect the calendar again.
var ErrNoRefreshToken = errors.New("calendar: access token expired and there is no refresh token")

// CalendarEvent is the part of a Google Calendar event the app writes (DESIGN.md §9.3).
type CalendarEvent struct {
	Summary       string
	Description   string
	Start, End    time.Time
	TimeZone      string
	RemindMinutes int
}

// GoogleCalendar calls the Google Calendar REST API with a user's OAuth token.
type GoogleCalendar struct {
	clientID, clientSecret string
}

// Fresh returns a token that is valid for at least another minute, refreshing it
// if needed. The second result reports whether it changed, so the caller can save it.
func (g *GoogleCalendar) Fresh(ctx context.Context, token social.Token) (social.Token, bool, error) {
	if token.ExpiresAt.IsZero() || date.Now(ctx).Add(time.Minute).Before(token.ExpiresAt) {
		return token, false, nil
	}
	refreshed, err := g.Refresh(ctx, token)

	return refreshed, err == nil, err
}

// Refresh trades the refresh token for a new access token. Google keeps the same
// refresh token, so it is copied over.
func (g *GoogleCalendar) Refresh(ctx context.Context, token social.Token) (social.Token, error) {
	if token.Refresh == "" {
		return token, ErrNoRefreshToken
	}

	type tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	res, err := httpclient.Form(url.Values{
		"client_id":     {g.clientID},
		"client_secret": {g.clientSecret},
		"refresh_token": {token.Refresh},
		"grant_type":    {"refresh_token"},
	}).EnsureSuccessful().Post(ctx, "https://oauth2.googleapis.com/token")
	if err != nil {
		return token, err
	}
	body, err := res.JSON[tokenResponse]()
	if err != nil {
		return token, err
	}

	token.Access = body.AccessToken
	token.ExpiresAt = date.Now(ctx).Add(time.Duration(body.ExpiresIn) * time.Second)

	return token, nil
}

// Revoke asks Google to forget the grant, so disconnecting really removes access.
func (g *GoogleCalendar) Revoke(ctx context.Context, token social.Token) error {
	_, err := httpclient.Form(url.Values{"token": {cmp.Or(token.Refresh, token.Access)}}).
		EnsureSuccessful().
		Post(ctx, "https://oauth2.googleapis.com/revoke")

	return err
}

// IsGone reports whether err is Google saying the calendar or event no longer
// exists (404 Not Found or 410 Gone), for example because the user deleted it.
func IsGone(err error) bool {
	statusErr, ok := errors.AsType[*httpclient.StatusError](err)

	return ok && (statusErr.Response.Status == http.StatusNotFound || statusErr.Response.Status == http.StatusGone)
}

// CreateCalendar creates a secondary calendar owned by the user and returns its ID.
func (g *GoogleCalendar) CreateCalendar(ctx context.Context, access, name, timeZone string) (string, error) {
	type created struct {
		ID string `json:"id"`
	}
	res, err := httpclient.Token(access).
		JSON(map[string]string{"summary": name, "timeZone": timeZone}).
		EnsureSuccessful().
		Post(ctx, calendarAPI+"/calendars")
	if err != nil {
		return "", err
	}
	body, err := res.JSON[created]()

	return body.ID, err
}

// DeleteCalendar deletes a calendar the app created, with all its events.
func (g *GoogleCalendar) DeleteCalendar(ctx context.Context, access, calendarID string) error {
	_, err := httpclient.Token(access).EnsureSuccessful().
		Delete(ctx, calendarAPI+"/calendars/"+url.PathEscape(calendarID))

	return err
}

// InsertEvent adds an event and returns its ID.
func (g *GoogleCalendar) InsertEvent(ctx context.Context, access, calendarID string, event CalendarEvent) (string, error) {
	type created struct {
		ID string `json:"id"`
	}
	res, err := httpclient.Token(access).
		JSON(eventBody(event)).
		EnsureSuccessful().
		Post(ctx, calendarAPI+"/calendars/"+url.PathEscape(calendarID)+"/events")
	if err != nil {
		return "", err
	}
	body, err := res.JSON[created]()

	return body.ID, err
}

// PatchEvent replaces the fields the app manages on an existing event.
func (g *GoogleCalendar) PatchEvent(ctx context.Context, access, calendarID, eventID string, event CalendarEvent) error {
	_, err := httpclient.Token(access).
		JSON(eventBody(event)).
		EnsureSuccessful().
		Patch(ctx, calendarAPI+"/calendars/"+url.PathEscape(calendarID)+"/events/"+url.PathEscape(eventID))

	return err
}

// DeleteEvent removes an event.
func (g *GoogleCalendar) DeleteEvent(ctx context.Context, access, calendarID, eventID string) error {
	_, err := httpclient.Token(access).EnsureSuccessful().
		Delete(ctx, calendarAPI+"/calendars/"+url.PathEscape(calendarID)+"/events/"+url.PathEscape(eventID))

	return err
}

// eventBody is the events.insert/patch JSON: start and end with the user's timezone,
// and a popup reminder instead of the calendar's defaults (DESIGN.md §9.3).
func eventBody(e CalendarEvent) map[string]any {
	moment := func(t time.Time) map[string]string {
		return map[string]string{"dateTime": t.Format(time.RFC3339), "timeZone": e.TimeZone}
	}

	return map[string]any{
		"summary":     e.Summary,
		"description": e.Description,
		"start":       moment(e.Start),
		"end":         moment(e.End),
		"reminders": map[string]any{
			"useDefault": false,
			"overrides":  []map[string]any{{"method": "popup", "minutes": e.RemindMinutes}},
		},
	}
}
