package repositories

import (
	"context"
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type JobLease struct {
	WorkerID  string
	Digest    string
	ExpiresAt time.Time
}

type JobOutcome struct {
	Status    models.QueueJobStatus
	WorkerID  *string
	Result    jsontext.Value
	LastError *string
}

func (QueueJobs) Claim(ctx context.Context, userID int64, queue string, jobTypes []string, lease JobLease, now time.Time, limit int) (models.QueueJob, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.QueueJob, error) {
		job, err := ownedQueueJobs(userID).WhereEq("queue", queue).WhereIn("type", jobTypes).WhereLt("attempts", limit).
			WhereGroup(func(query *model.Builder[models.QueueJob]) *model.Builder[models.QueueJob] {
				return query.WhereEq("status", models.QueueJobPending).
					OrWhereGroup(func(expired *model.Builder[models.QueueJob]) *model.Builder[models.QueueJob] {
						return expired.WhereEq("status", models.QueueJobRunning).WhereLe("lease_expires_at", now)
					})
			}).OrderByDesc("priority").OrderBy("id").LockForUpdate().SkipLocked().First(ctx)
		if err != nil {
			return job, err
		}
		err = model.Update(ctx, &job, db.Values{
			"status":           models.QueueJobRunning,
			"attempts":         job.Attempts + 1,
			"worker_id":        lease.WorkerID,
			"lease_digest":     lease.Digest,
			"lease_expires_at": lease.ExpiresAt,
		})
		return job, err
	})
}

func (QueueJobs) MarkExhausted(ctx context.Context, userID int64, queue string, now time.Time, limit int, message string) error {
	expired := db.Table("queue_jobs").Select("id").WhereEq("user_id", userID).WhereEq("queue", queue).
		WhereEq("status", models.QueueJobRunning).WhereLe("lease_expires_at", now).WhereGe("attempts", limit).
		OrderBy("id").Limit(100).SkipLocked()
	_, err := db.Table("queue_jobs").WhereIn("id", expired).Update(ctx, db.Values{
		"status": models.QueueJobFailed, "last_error": message, "lease_digest": nil, "lease_expires_at": nil, "updated_at": now,
	})
	return err
}

func (QueueJobs) RenewLease(ctx context.Context, userID, jobID int64, digest string, now, expiresAt time.Time) (*models.QueueJob, error) {
	return updateLease(ctx, userID, jobID, digest, now, db.Values{"lease_expires_at": expiresAt})
}

func (QueueJobs) EndLease(ctx context.Context, userID, jobID int64, digest string, now time.Time, outcome JobOutcome) (*models.QueueJob, error) {
	var result *db.JSON[jsontext.Value]
	if len(outcome.Result) != 0 {
		result = new(db.NewJSON(outcome.Result))
	}
	return updateLease(ctx, userID, jobID, digest, now, db.Values{
		"status": outcome.Status, "worker_id": outcome.WorkerID, "last_error": outcome.LastError, "result": result,
		"lease_digest": nil, "lease_expires_at": nil,
	})
}

func updateLease(ctx context.Context, userID, jobID int64, digest string, now time.Time, changes db.Values) (*models.QueueJob, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.QueueJob, error) {
		query := ownedQueueJobs(userID).WhereEq("id", jobID)
		count, err := query.WhereEq("status", models.QueueJobRunning).WhereEq("lease_digest", digest).
			WhereGt("lease_expires_at", now).Update(ctx, changes)
		if err != nil || count == 0 {
			return nil, err
		}
		job, err := query.First(ctx)
		return &job, err
	})
}
