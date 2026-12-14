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
	accounts.Post("/register", users.Register).
		Limits(web.Limits{Body: 4 << 10}).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-register"))
	accounts.Post("/login", apitokens.Login).
		Limits(web.Limits{Body: 4 << 10}).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-login"))

	signedIn := route.Middleware(auth.Via(apitokens.UserFromBearerToken))
	signedIn.Get("/auth/me", users.GetProfile)
	signedIn.Post("/auth/logout", apitokens.Logout)

	jobs := signedIn.Prefix("/jobs")
	jobs.Get("/", queuejobs.List)
	jobs.Post("/", queuejobs.Enqueue).Limits(web.Limits{Body: 64 << 10})
	jobs.Get("/{job}", queuejobs.Get)
	jobs.Patch("/{job}", queuejobs.Update).Limits(web.Limits{Body: 64 << 10})
	jobs.Delete("/{job}", queuejobs.Cancel)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
