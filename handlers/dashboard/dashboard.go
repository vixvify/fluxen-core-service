package dashboard

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Page(section string) func(*web.Request) *web.Response {
	return func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"section": section})
	}
}

func Job(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	if id < 1 {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Dashboard", inertia.Props{"section": "job", "jobId": r.PathValue("job")})
}
