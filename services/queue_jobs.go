package services

import (
	"context"
	"encoding/json/jsontext"
	"errors"

	"go.laravel.com/pagination"

	"app/models"
	"app/repositories"
)

var (
	ErrQueueJobNotFound   = repositories.ErrQueueJobNotFound
	ErrQueueJobNotPending = errors.New("queue job is not pending")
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
	return q.repository.Find(ctx, userID, jobID)
}

func (q QueueJobs) Update(ctx context.Context, userID, jobID int64, jobType *string, payload jsontext.Value) (models.QueueJob, error) {
	job, err := q.repository.UpdateIfStatus(ctx, userID, jobID, models.QueueJobPending, repositories.QueueJobChanges{
		Type: jobType, Payload: payload,
	})
	if err == nil && job.Status != models.QueueJobPending {
		return job, ErrQueueJobNotPending
	}
	return job, err
}

func (q QueueJobs) Cancel(ctx context.Context, userID, jobID int64) error {
	canceled := models.QueueJobCanceled
	job, err := q.repository.UpdateIfStatus(ctx, userID, jobID, models.QueueJobPending, repositories.QueueJobChanges{
		Status: &canceled,
	})
	if err == nil && job.Status != canceled {
		return ErrQueueJobNotPending
	}
	return err
}
