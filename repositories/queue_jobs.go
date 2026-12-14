package repositories

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

var ErrQueueJobNotFound = errors.New("queue job not found")

type QueueJobs struct{}

type QueueJobChanges struct {
	Type    *string
	Payload jsontext.Value
	Status  *models.QueueJobStatus
}

func (QueueJobs) List(ctx context.Context, userID int64, status models.QueueJobStatus, page pagination.Page) (*pagination.Paginator[models.QueueJob], error) {
	query := ownedQueueJobs(userID).OrderByDesc("id")
	if status != "" {
		query = query.WhereEq("status", status)
	}
	jobs, err := query.Paginate(db.Writer(ctx), page)
	if err != nil {
		return jobs, fmt.Errorf("list queue jobs: %w", err)
	}
	return jobs, nil
}

func (QueueJobs) Create(ctx context.Context, userID int64, jobType string, payload jsontext.Value, status models.QueueJobStatus) (models.QueueJob, error) {
	job := models.QueueJob{UserID: userID, Type: jobType, Payload: db.NewJSON(payload), Status: status}
	if err := model.Create(ctx, &job); err != nil {
		return job, fmt.Errorf("create queue job: %w", err)
	}
	return job, nil
}

func (QueueJobs) Find(ctx context.Context, userID, id int64) (models.QueueJob, error) {
	job, err := ownedQueueJobs(userID).Find(db.Writer(ctx), id)
	return job, queueJobError(err)
}

// UpdateIfStatus returns the current job when its status differs from expected.
func (QueueJobs) UpdateIfStatus(ctx context.Context, userID, id int64, expected models.QueueJobStatus, changes QueueJobChanges) (models.QueueJob, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.QueueJob, error) {
		job, err := ownedQueueJobs(userID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return job, queueJobError(err)
		}
		if job.Status != expected {
			return job, nil
		}

		values := db.Values{}
		if changes.Type != nil {
			values["type"] = *changes.Type
		}
		if changes.Payload != nil {
			values["payload"] = db.NewJSON(changes.Payload)
		}
		if changes.Status != nil {
			values["status"] = *changes.Status
		}
		if err := model.Update(ctx, &job, values); err != nil {
			return job, fmt.Errorf("update queue job: %w", err)
		}
		return job, nil
	})
}

func ownedQueueJobs(userID int64) *model.Builder[models.QueueJob] {
	return model.Query[models.QueueJob]().WhereEq("user_id", userID)
}

func queueJobError(err error) error {
	if db.IsNotFound(err) {
		return ErrQueueJobNotFound
	}
	if err != nil {
		return fmt.Errorf("find queue job: %w", err)
	}
	return nil
}
