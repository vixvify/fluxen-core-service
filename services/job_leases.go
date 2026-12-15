package services

import (
	"context"
	"crypto/rand"
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/repositories"
)

const (
	jobLeaseDuration = time.Minute
	jobAttemptLimit  = 3
)

type JobReport struct {
	Status models.QueueJobStatus
	Result jsontext.Value
	Error  *string
	Retry  bool
}

func (q QueueJobs) Claim(ctx context.Context, userID int64, queue, workerID string, jobTypes []string) (*models.QueueJobClaim, error) {
	if queue == "" {
		queue = models.DefaultQueue
	}
	now := date.Now(ctx).UTC()
	if err := q.repository.MarkExhausted(ctx, userID, queue, now, jobAttemptLimit, "The last worker lease expired."); err != nil {
		return nil, err
	}
	token := rand.Text()
	job, err := q.repository.Claim(ctx, userID, queue, jobTypes, repositories.JobLease{
		WorkerID: workerID, Digest: tokenDigest(token), ExpiresAt: now.Add(jobLeaseDuration),
	}, now, jobAttemptLimit)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &models.QueueJobClaim{Job: job, LeaseToken: token}, nil
}

func (q QueueJobs) RenewLease(ctx context.Context, userID, jobID int64, token string) (*models.QueueJob, error) {
	now := date.Now(ctx).UTC()
	job, err := q.repository.RenewLease(ctx, userID, jobID, tokenDigest(token), now, now.Add(jobLeaseDuration))
	if err != nil || job != nil {
		return job, err
	}
	if _, err := q.Find(ctx, userID, jobID); err != nil {
		return nil, err
	}
	return nil, fail(ErrorConflict, "This worker lease is no longer active.")
}

func (q QueueJobs) Report(ctx context.Context, userID, jobID int64, token string, report JobReport) (*models.QueueJob, error) {
	job, err := q.Find(ctx, userID, jobID)
	if err != nil {
		return nil, err
	}
	outcome := repositories.JobOutcome{
		Status: report.Status, WorkerID: job.WorkerID, Result: report.Result, LastError: report.Error,
	}
	if report.Status == models.QueueJobFailed && report.Retry && job.Attempts < jobAttemptLimit {
		outcome.Status = models.QueueJobPending
		outcome.WorkerID = nil
	}
	updated, err := q.repository.EndLease(ctx, userID, jobID, tokenDigest(token), date.Now(ctx).UTC(), outcome)
	if err != nil || updated != nil {
		return updated, err
	}
	return nil, fail(ErrorConflict, "This worker lease is no longer active.")
}
