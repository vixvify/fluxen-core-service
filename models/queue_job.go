package models

import (
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/db"
)

type QueueJob struct {
	ID             int64                    `json:"id"`
	UserID         int64                    `json:"-"`
	Queue          string                   `json:"queue" db:",default"`
	Type           string                   `json:"type"`
	Payload        db.JSON[jsontext.Value]  `json:"payload"`
	Status         QueueJobStatus           `json:"status"`
	Priority       int                      `json:"priority" db:",default"`
	Attempts       int                      `json:"attempts" db:",default"`
	WorkerID       *string                  `json:"worker_id"`
	LeaseDigest    *string                  `json:"-"`
	LeaseExpiresAt *time.Time               `json:"lease_expires_at"`
	Result         *db.JSON[jsontext.Value] `json:"result"`
	LastError      *string                  `json:"last_error"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

const (
	DefaultQueue     = "default"
	QueueNamePattern = `^[A-Za-z0-9][A-Za-z0-9_.:-]{0,99}$`
)

type QueueJobStatus string

const (
	QueueJobPending   QueueJobStatus = "pending"
	QueueJobRunning   QueueJobStatus = "running"
	QueueJobCompleted QueueJobStatus = "completed"
	QueueJobFailed    QueueJobStatus = "failed"
	QueueJobCanceled  QueueJobStatus = "canceled"
)

type QueueJobClaim struct {
	Job        QueueJob `json:"job"`
	LeaseToken string   `json:"lease_token"`
}

type QueueSummary struct {
	Queue     string `json:"queue"`
	Pending   int64  `json:"pending"`
	Running   int64  `json:"running"`
	Completed int64  `json:"completed"`
	Failed    int64  `json:"failed"`
	Canceled  int64  `json:"canceled"`
}
