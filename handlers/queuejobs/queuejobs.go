package queuejobs

import (
	"encoding/json/jsontext"
	"errors"
	"net/http"
	"regexp"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

var jobTypePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,99}$`)

type jobInput struct {
	Type    validation.Sometimes[string] `json:"type"`
	Payload jsontext.Value               `json:"payload"`
}

func Index(r *web.Request) *web.Response {
	var filter struct {
		Status models.QueueJobStatus `json:"status"`
	}
	if err := r.QueryInto(&filter); err != nil {
		return web.Fail(err)
	}
	switch filter.Status {
	case "", models.QueueJobPending, models.QueueJobCanceled:
	default:
		return web.Invalid("status", "The status must be pending or canceled.")
	}

	jobs, err := services.From(r).QueueJobs.List(r, models.CurrentUser(r).ID, filter.Status, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(jobs)
}

func Store(r *web.Request) *web.Response {
	form, failure := readJobInput(r, true)
	if failure != nil {
		return failure
	}
	job, err := services.From(r).QueueJobs.Create(r, models.CurrentUser(r).ID, form.Type.Value, form.Payload)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(job).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	job, err := services.From(r).QueueJobs.Find(r, models.CurrentUser(r).ID, id)
	if errors.Is(err, services.ErrQueueJobNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(job)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	form, failure := readJobInput(r, false)
	if failure != nil {
		return failure
	}
	var jobType *string
	if form.Type.Present {
		jobType = &form.Type.Value
	}

	job, err := services.From(r).QueueJobs.Update(r, models.CurrentUser(r).ID, id, jobType, form.Payload)
	if err != nil {
		return jobWriteFailure(err, "Only pending jobs can be edited.")
	}

	return web.JSON(job)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).QueueJobs.Cancel(r, models.CurrentUser(r).ID, id); err != nil {
		return jobWriteFailure(err, "Only pending jobs can be canceled.")
	}

	return web.NoContent()
}

func jobWriteFailure(err error, conflictMessage string) *web.Response {
	switch {
	case errors.Is(err, services.ErrQueueJobNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, services.ErrQueueJobNotPending):
		return web.Abortf(http.StatusConflict, "%s", conflictMessage)
	default:
		return web.Fail(err)
	}
}

func readJobInput(r *web.Request, creating bool) (jobInput, *web.Response) {
	var form jobInput
	if err := r.JSONInto(&form); err != nil {
		return form, web.Fail(err)
	}
	if (creating || form.Type.Present) && !jobTypePattern.MatchString(form.Type.Value) {
		return form, web.Invalid("type", "The type must start with a letter or digit and contain up to 100 letters, digits, or ._:- characters.")
	}
	if (creating || len(form.Payload) > 0) && form.Payload.Kind() != '{' {
		return form, web.Invalid("payload", "The payload must be a JSON object.")
	}
	if !form.Type.Present && len(form.Payload) == 0 {
		return form, web.Invalid("type", "Send at least one of type or payload.")
	}

	return form, nil
}
