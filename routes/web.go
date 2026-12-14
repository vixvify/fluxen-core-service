package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.Redirect("/dashboard")
	})

	console := route.Prefix("/dashboard")
	console.Get("/", dashboard.Page("overview"))
	console.Get("/jobs", dashboard.Page("jobs"))
	console.Get("/jobs/{job}", dashboard.Job)
	console.Get("/queues", dashboard.Page("queues"))
	console.Get("/workers", dashboard.Page("workers"))
	console.Get("/scheduled-jobs", dashboard.Page("scheduled"))
	console.Get("/projects", dashboard.Page("projects"))
	console.Get("/api-keys", dashboard.Page("keys"))
	console.Get("/playground", dashboard.Page("playground"))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
