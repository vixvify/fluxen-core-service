package repositories

import (
	"context"
	"encoding/json/jsontext"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

type QueueJobs struct{}

type QueueJobChanges struct {
	Queue    *string
	Type     *string
	Payload  jsontext.Value
	Priority *int
	Status   *models.QueueJobStatus
}

func (QueueJobs) List(ctx context.Context, userID int64, queue string, status models.QueueJobStatus, page pagination.Page) (*pagination.Paginator[models.QueueJob], error) {
	query := ownedQueueJobs(userID).OrderByDesc("id")
	if queue != "" {
		query = query.WhereEq("queue", queue)
	}
	if status != "" {
		query = query.WhereEq("status", status)
	}
	return query.Paginate(db.Writer(ctx), page)
}

func (QueueJobs) ListQueues(ctx context.Context, userID int64, page pagination.Page) (*pagination.Paginator[models.QueueSummary], error) {
	return db.Table("queue_jobs").WhereEq("user_id", userID).Select("queue").
		SelectRaw("COUNT(*) FILTER (WHERE status = ?) AS pending", models.QueueJobPending).
		SelectRaw("COUNT(*) FILTER (WHERE status = ?) AS running", models.QueueJobRunning).
		SelectRaw("COUNT(*) FILTER (WHERE status = ?) AS completed", models.QueueJobCompleted).
		SelectRaw("COUNT(*) FILTER (WHERE status = ?) AS failed", models.QueueJobFailed).
		SelectRaw("COUNT(*) FILTER (WHERE status = ?) AS canceled", models.QueueJobCanceled).
		GroupBy("queue").OrderBy("queue").Paginate[models.QueueSummary](db.Writer(ctx), page)
}

func (QueueJobs) Create(ctx context.Context, job models.QueueJob) (models.QueueJob, error) {
	err := model.Create(ctx, &job)
	return job, err
}

func (QueueJobs) Find(ctx context.Context, userID, id int64) (models.QueueJob, error) {
	return ownedQueueJobs(userID).Find(db.Writer(ctx), id)
}

func (QueueJobs) UpdateIfStatus(ctx context.Context, userID, id int64, expected models.QueueJobStatus, changes QueueJobChanges) (models.QueueJob, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.QueueJob, error) {
		job, err := ownedQueueJobs(userID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return job, err
		}
		if job.Status != expected {
			return job, nil
		}

		values := db.Values{}
		if changes.Queue != nil {
			values["queue"] = *changes.Queue
		}
		if changes.Type != nil {
			values["type"] = *changes.Type
		}
		if changes.Payload != nil {
			values["payload"] = db.NewJSON(changes.Payload)
		}
		if changes.Priority != nil {
			values["priority"] = *changes.Priority
		}
		if changes.Status != nil {
			values["status"] = *changes.Status
		}
		err = model.Update(ctx, &job, values)
		return job, err
	})
}

func ownedQueueJobs(userID int64) *model.Builder[models.QueueJob] {
	return model.Query[models.QueueJob]().WhereEq("user_id", userID)
}
