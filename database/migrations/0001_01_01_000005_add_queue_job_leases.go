package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addQueueJobLeases(ctx context.Context) error {
	return schema.Alter(ctx, "queue_jobs", func(table *schema.Blueprint) {
		table.String("queue").Length(100).Default("default")
		table.Integer("priority").Default(0)
		table.Integer("attempts").Default(0)
		table.String("worker_id").Length(100).Nullable()
		table.String("lease_digest").Length(64).Nullable()
		table.Timestamp("lease_expires_at").Nullable()
		table.JSON("result").Nullable()
		table.Text("last_error").Nullable()
		table.DropCheck("queue_jobs_status_check")
		table.Check("queue_jobs_lifecycle_status_check", "status IN ('pending', 'running', 'completed', 'failed', 'canceled')")
		table.Check("queue_jobs_priority_check", "priority BETWEEN 0 AND 100")
		table.Check("queue_jobs_lease_check", "(status = 'running' AND worker_id IS NOT NULL AND lease_digest IS NOT NULL AND lease_expires_at IS NOT NULL) OR (status <> 'running' AND lease_digest IS NULL AND lease_expires_at IS NULL)")
		table.Index("user_id", "queue", "status", "type", "priority", "id")
		table.Index("user_id", "queue", "status", "lease_expires_at")
	})
}
