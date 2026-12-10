package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/appcontacts"
	"app/handlers/applications"
	"app/handlers/applicationstatus"
	"app/handlers/archives"
	"app/handlers/backups"
	"app/handlers/calendarconnections"
	"app/handlers/companies"
	"app/handlers/contacts"
	"app/handlers/dashboard"
	"app/handlers/emailverification"
	"app/handlers/notes"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/registrations"
	"app/handlers/reminderretries"
	"app/handlers/reminders"
	"app/handlers/search"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/sociallogin"
	"app/handlers/verificationlinks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)

		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset-links"))
		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-resets"))

		route.Get("/auth/google/redirect", sociallogin.Redirect)
	})
	// Not guests-only: calendar connects come back here too, while signed in (§9.4).
	route.Get("/auth/google/callback", sociallogin.Callback)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", emailverification.Show).Name("verification.notice")
		route.Post("/email/verification-notification", verificationlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verificationlinks.Show).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
			route.Get("/", dashboard.Show).Name("dashboard")
			route.Get("/search", search.Index).Name("search")
			route.Resource("applications", routing.Resource{
				Index: applications.Index, Create: applications.Create, Store: applications.Store,
				Show: applications.Show, Edit: applications.Edit, Update: applications.Update,
				Destroy: applications.Destroy,
			})
			route.Patch("/applications/{application}/status", applicationstatus.Update)
			route.Post("/applications/{application}/archive", archives.Store)
			route.Delete("/applications/{application}/archive", archives.Destroy)
			route.Post("/applications/{application}/notes", notes.Store)
			route.Patch("/applications/{application}/notes/{event}", notes.Update)
			route.Delete("/applications/{application}/notes/{event}", notes.Destroy)
			route.Post("/applications/{application}/contacts", appcontacts.Store)
			route.Delete("/applications/{application}/contacts/{contact}", appcontacts.Destroy)
			route.Prefix("/applications/{application}").Name("applications.").
				Resource("reminders", routing.Resource{Store: reminders.Store, Update: reminders.Update, Destroy: reminders.Destroy})
			route.Post("/reminders/{reminder}/retry", reminderretries.Store)
			route.Singleton("settings", routing.Singleton{Show: settings.Show, Update: settings.Update})
			route.Get("/settings/calendar/connect", calendarconnections.Create)
			route.Delete("/settings/calendar", calendarconnections.Destroy)
			route.Get("/settings/backup", backups.Show)
			route.Resource("companies", routing.Resource{
				Index: companies.Index, Create: companies.Create, Store: companies.Store,
				Show: companies.Show, Edit: companies.Edit, Update: companies.Update,
				Destroy: companies.Destroy,
			})
			route.Resource("contacts", routing.Resource{
				Index: contacts.Index, Create: contacts.Create, Store: contacts.Store,
				Show: contacts.Show, Edit: contacts.Edit, Update: contacts.Update,
				Destroy: contacts.Destroy,
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
