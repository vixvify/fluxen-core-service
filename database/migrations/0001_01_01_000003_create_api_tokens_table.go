package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPITokensTable(ctx context.Context) error {
	return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.String("digest").Length(64).Primary()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("expires_at")
		table.Index("user_id")
	})
}
