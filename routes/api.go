package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/queuejobs"
	"app/handlers/users"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	accounts := route.Prefix("/auth")
	accounts.Post("/register", users.Store).
		Limits(web.Limits{Body: 4 << 10}).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-register"))
	accounts.Post("/login", apitokens.Store).
		Limits(web.Limits{Body: 4 << 10}).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-login"))

	signedIn := route.Middleware(auth.Via(apitokens.User))
	signedIn.Get("/auth/me", users.Show)
	signedIn.Post("/auth/logout", apitokens.Destroy)

	jobs := signedIn.Prefix("/jobs")
	jobs.Get("/", queuejobs.Index)
	jobs.Post("/", queuejobs.Store).Limits(web.Limits{Body: 64 << 10})
	jobs.Get("/{job}", queuejobs.Show)
	jobs.Patch("/{job}", queuejobs.Update).Limits(web.Limits{Body: 64 << 10})
	jobs.Delete("/{job}", queuejobs.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
