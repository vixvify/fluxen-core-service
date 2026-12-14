package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/repositories"
)

type Services struct {
	Accounts  Accounts
	QueueJobs QueueJobs
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Accounts:  Accounts{repository: repositories.Accounts{}},
		QueueJobs: QueueJobs{repository: repositories.QueueJobs{}},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
