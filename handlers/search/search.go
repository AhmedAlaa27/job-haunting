package search

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tracking"
)

type Query struct {
	Q string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}

	results, err := tracking.Search(r, models.CurrentUser(r).ID, query.Q)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Search", inertia.Props{
		"q":       query.Q,
		"results": results,
	})
}
