package jobclaims

import (
	"encoding/json/jsontext"
	"strings"
	"unicode/utf8"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apiresponse"
	"app/models"
	"app/services"
)

type claimInput struct {
	Queue    string   `json:"queue"`
	WorkerID string   `json:"worker_id"`
	Types    []string `json:"types"`
}

func (f *claimInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Queue, rule.Regex(models.QueueNamePattern)),
		rule.Field(&f.WorkerID, rule.Required, rule.Regex(models.QueueNamePattern)),
		rule.Field(&f.Types, rule.Required, rule.Max(25), rule.Each(rule.Required, rule.Regex(models.QueueNamePattern), rule.Distinct)),
	)
}

type leaseInput struct {
	LeaseToken string `json:"lease_token"`
}

func (f *leaseInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.LeaseToken, rule.Required, rule.Max(128)))
}

type outcomeInput struct {
	LeaseToken string                `json:"lease_token"`
	Status     models.QueueJobStatus `json:"status"`
	Result     jsontext.Value        `json:"result"`
	Error      string                `json:"error"`
	Retry      bool                  `json:"retry"`
}

// Claim reserves the highest-priority eligible job for one worker.
func Claim(r *web.Request) *web.Response {
	var form claimInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	claim, err := services.From(r).QueueJobs.Claim(r, models.CurrentUser(r).ID, form.Queue, form.WorkerID, form.Types)
	if err != nil {
		return apiresponse.Error(err)
	}
	if claim == nil {
		return web.NoContent()
	}
	return apiresponse.Created(*claim).WithHeader("Cache-Control", "no-store")
}

// Renew extends the deadline of an active claim without using another attempt.
//
//openapi:response 409 @error "This worker lease is no longer active."
func Renew(r *web.Request) *web.Response {
	jobID, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	var form leaseInput
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	job, err := services.From(r).QueueJobs.RenewLease(r, models.CurrentUser(r).ID, jobID, form.LeaseToken)
	if err != nil {
		return apiresponse.Error(err)
	}
	return apiresponse.OK(*job)
}

// Report records the outcome of the active claim and releases it.
//
//openapi:response 409 @error "This worker lease is no longer active."
func Report(r *web.Request) *web.Response {
	jobID, err := r.PathInt("job")
	if err != nil {
		return web.Fail(err)
	}
	var form outcomeInput
	if err := r.JSONInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.LeaseToken == "" || len(form.LeaseToken) > 128 {
		return web.Invalid("lease_token", "Provide the lease token from the claim response.")
	}

	report := services.JobReport{Status: form.Status}
	message := strings.TrimSpace(form.Error)
	switch form.Status {
	case models.QueueJobCompleted:
		if message != "" || form.Retry {
			return web.Invalid("status", "A completed job cannot report an error or request a retry.")
		}
		if len(form.Result) > 0 && form.Result.Kind() != '{' {
			return web.Invalid("result", "The result must be a JSON object.")
		}
		report.Result = form.Result
	case models.QueueJobFailed:
		if len(form.Result) > 0 {
			return web.Invalid("result", "Only completed jobs can report a result.")
		}
		if message == "" || utf8.RuneCountInString(message) > 1000 || strings.ContainsRune(message, 0) {
			return web.Invalid("error", "Provide an error message of up to 1,000 characters.")
		}
		report.Error, report.Retry = &message, form.Retry
	default:
		return web.Invalid("status", "The outcome must be completed or failed.")
	}
	job, err := services.From(r).QueueJobs.Report(r, models.CurrentUser(r).ID, jobID, form.LeaseToken, report)
	if err != nil {
		return apiresponse.Error(err)
	}
	return apiresponse.OK(*job)
}
