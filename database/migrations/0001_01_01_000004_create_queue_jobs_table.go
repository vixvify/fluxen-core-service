package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQueueJobsTable(ctx context.Context) error {
	return schema.Create(ctx, "queue_jobs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type").Length(100)
		table.JSON("payload")
		table.Enum("status", "pending", "canceled")
		table.Timestamps()
		table.Index("user_id", "id")
	})
}
