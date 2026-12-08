package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// ponytail: placeholder until the Kanban board lands in M5.
func Show(r *web.Request) *web.Response {
	return inertia.Render("Dashboard")
}
