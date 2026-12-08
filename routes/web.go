package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/emailverification"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/registrations"
	"app/handlers/sessions"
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
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", emailverification.Show).Name("verification.notice")
		route.Post("/email/verification-notification", verificationlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verificationlinks.Show).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
			route.Get("/", dashboard.Show).Name("dashboard")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
