package queues

import (
	"go.laravel.com/web"

	"app/handlers/apiresponse"
	"app/models"
	"app/services"
)

func List(r *web.Request) *web.Response {
	queues, err := services.From(r).QueueJobs.ListQueues(r, models.CurrentUser(r).ID, r.Page(25))
	if err != nil {
		return apiresponse.Error(err)
	}
	return apiresponse.Paginated(queues)
}
