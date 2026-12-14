package models

import (
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/db"
)

type QueueJob struct {
	ID        int64                   `json:"id"`
	UserID    int64                   `json:"-"`
	Type      string                  `json:"type"`
	Payload   db.JSON[jsontext.Value] `json:"payload"`
	Status    QueueJobStatus          `json:"status"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

type QueueJobStatus string

const (
	QueueJobPending  QueueJobStatus = "pending"
	QueueJobCanceled QueueJobStatus = "canceled"
)
