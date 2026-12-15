package queuejobs

import (
	"encoding/json/jsontext"
	"regexp"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/handlers/apiresponse"
	"app/models"
	"app/services"
)

var queueNamePattern = regexp.MustCompile(models.QueueNamePattern)

type jobInput struct {
	Queue    validation.Sometimes[string] `json:"queue"`
	Type     validation.Sometimes[string] `json:"type"`
	Payload  jsontext.Value               `json:"payload"`
	Priority validation.Sometimes[*int]   `json:"priority"`
}

func List(r *web.Request) *web.Response {
	var filter struct {
		Queue  string                `json:"queue"`
		Status models.QueueJobStatus `json:"status"`
	}
	if err := r.QueryInto(&filter); err != nil {
		return web.Fail(err)
	}
	if filter.Queue != "" && !queueNamePattern.MatchString(filter.Queue) {
		return web.Invalid("queue", "The queue name is invalid.")
	}
	switch filter.Status {
	case "", models.QueueJobPending, models.QueueJobRunning, models.QueueJobCompleted, models.QueueJobFailed, models.QueueJobCanceled:
	default:
		return web.Invalid("status", "The status must be pending, running, completed, failed, or canceled.")
	}

	jobs, err := services.From(r).QueueJobs.List(r, models.CurrentUser(r).ID, filter.Queue, filter.Status, r.Page(25))
	if err != nil {
		return apiresponse.Error(err)
	}

	return apiresponse.Paginated(jobs)
}

func Enqueue(r *web.Request) *web.Response {
	form, failure := readJobInput(r, true)
	if failure != nil {
		return failure
	}
	priority := 0
	if form.Priority.Present {
		priority = *form.Priority.Value
	}
	job, err := services.From(r).QueueJobs.Create(r, models.CurrentUser(r).ID, form.Queue.Value, form.Type.Value, form.Payload, priority)
	if err != nil {
		return apiresponse.Error(err)
	}

	return apiresponse.Created(job)
}

func Get(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	job, err := services.From(r).QueueJobs.Find(r, models.CurrentUser(r).ID, id)
	if err != nil {
		return apiresponse.Error(err)
	}

	return apiresponse.OK(job)
}

//openapi:response 409 @error "Only pending jobs can be edited."
func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	form, failure := readJobInput(r, false)
	if failure != nil {
		return failure
	}
	var queue, jobType *string
	if form.Queue.Present {
		queue = &form.Queue.Value
	}
	if form.Type.Present {
		jobType = &form.Type.Value
	}

	job, err := services.From(r).QueueJobs.Update(r, models.CurrentUser(r).ID, id, queue, jobType, form.Payload, form.Priority.Value)
	if err != nil {
		return apiresponse.Error(err)
	}

	return apiresponse.OK(job)
}

//openapi:response 409 @error "Only pending jobs can be canceled."
func Cancel(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).QueueJobs.Cancel(r, models.CurrentUser(r).ID, id); err != nil {
		return apiresponse.Error(err)
	}

	return web.NoContent()
}

func readJobInput(r *web.Request, creating bool) (jobInput, *web.Response) {
	var form jobInput
	if err := r.JSONInto(&form); err != nil {
		return form, web.Fail(err)
	}
	if (creating || form.Type.Present) && !queueNamePattern.MatchString(form.Type.Value) {
		return form, web.Invalid("type", "The type must start with a letter or digit and contain up to 100 letters, digits, or ._:- characters.")
	}
	if (creating || len(form.Payload) > 0) && form.Payload.Kind() != '{' {
		return form, web.Invalid("payload", "The payload must be a JSON object.")
	}
	if form.Queue.Present && !queueNamePattern.MatchString(form.Queue.Value) {
		return form, web.Invalid("queue", "The queue name is invalid.")
	}
	if form.Priority.Present && (form.Priority.Value == nil || *form.Priority.Value < 0 || *form.Priority.Value > 100) {
		return form, web.Invalid("priority", "The priority must be an integer from 0 to 100.")
	}
	if !form.Type.Present && len(form.Payload) == 0 && !form.Queue.Present && !form.Priority.Present {
		return form, web.Invalid("type", "Send at least one of type, payload, queue, or priority.")
	}

	return form, nil
}
