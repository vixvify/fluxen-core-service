package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apiresponse"
	authhandlers "app/handlers/auth"
	"app/handlers/jobclaims"
	"app/handlers/queuejobs"
	"app/handlers/queues"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	accounts := route.Prefix("/auth")
	accounts.Post("/register", authhandlers.Register).
		Limits(web.Limits{Body: 4 << 10}).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("api-register"))
	accounts.Post("/login", authhandlers.Login).
		Limits(web.Limits{Body: 4 << 10}).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("api-login"))

	signedIn := route.Middleware(auth.Via(authhandlers.UserFromBearerToken))
	signedIn.Get("/auth/me", authhandlers.GetProfile)
	signedIn.Post("/auth/logout", authhandlers.Logout)
	signedIn.Get("/queues", queues.List)

	jobs := signedIn.Prefix("/jobs")
	jobs.Get("/", queuejobs.List)
	jobs.Post("/", queuejobs.Enqueue).Limits(web.Limits{Body: 64 << 10})
	jobs.Get("/{job}", queuejobs.Get)
	jobs.Patch("/{job}", queuejobs.Update).Limits(web.Limits{Body: 64 << 10})
	jobs.Delete("/{job}", queuejobs.Cancel)

	claims := signedIn.Prefix("/worker/claims")
	claims.Post("/", jobclaims.Claim).Limits(web.Limits{Body: 8 << 10})
	claims.Patch("/{job}/lease", jobclaims.Renew).Limits(web.Limits{Body: 2 << 10})
	claims.Post("/{job}/outcome", jobclaims.Report).Limits(web.Limits{Body: 64 << 10})
}

func version(*web.Request) *web.Response {
	return apiresponse.OK(map[string]string{"laravel": laravel.Version})
}
