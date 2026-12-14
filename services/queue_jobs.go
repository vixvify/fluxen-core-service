package services

import (
	"context"
	"encoding/json/jsontext"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/models"
	"app/repositories"
)

type QueueJobs struct {
	repository repositories.QueueJobs
}

func (q QueueJobs) List(ctx context.Context, userID int64, status models.QueueJobStatus, page pagination.Page) (*pagination.Paginator[models.QueueJob], error) {
	return q.repository.List(ctx, userID, status, page)
}

func (q QueueJobs) Create(ctx context.Context, userID int64, jobType string, payload jsontext.Value) (models.QueueJob, error) {
	return q.repository.Create(ctx, userID, jobType, payload, models.QueueJobPending)
}

func (q QueueJobs) Find(ctx context.Context, userID, jobID int64) (models.QueueJob, error) {
	job, err := q.repository.Find(ctx, userID, jobID)
	if err != nil {
		return job, jobLookupError(err)
	}
	return job, nil
}

func (q QueueJobs) Update(ctx context.Context, userID, jobID int64, jobType *string, payload jsontext.Value) (models.QueueJob, error) {
	job, err := q.repository.UpdateIfStatus(ctx, userID, jobID, models.QueueJobPending, repositories.QueueJobChanges{
		Type: jobType, Payload: payload,
	})
	if err != nil {
		return job, jobLookupError(err)
	}
	if job.Status != models.QueueJobPending {
		return job, fail(ErrorConflict, "Only pending jobs can be edited.")
	}
	return job, nil
}

func (q QueueJobs) Cancel(ctx context.Context, userID, jobID int64) error {
	canceled := models.QueueJobCanceled
	job, err := q.repository.UpdateIfStatus(ctx, userID, jobID, models.QueueJobPending, repositories.QueueJobChanges{
		Status: &canceled,
	})
	if err != nil {
		return jobLookupError(err)
	}
	if job.Status != canceled {
		return fail(ErrorConflict, "Only pending jobs can be canceled.")
	}
	return nil
}

func jobLookupError(err error) error {
	if db.IsNotFound(err) {
		return fail(ErrorNotFound, "Not Found")
	}
	return err
}
