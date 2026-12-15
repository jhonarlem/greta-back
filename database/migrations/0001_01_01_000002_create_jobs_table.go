package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Jobs guarda los trabajos pendientes y fallidos de la cola en base de datos
// Las tablas de lotes de trabajos no se crean porque la aplicacion no usa batches
func createJobsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("queue")
		table.LongText("payload")
		table.Integer("attempts").Default(0)
		table.Timestamp("reserved_at").Nullable()
		table.Timestamp("available_at")
		table.Timestamp("created_at")

		table.Index("queue", "id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "failed_jobs", func(table *schema.Blueprint) {
		table.ID()
		table.String("job_id").Length(36).Unique()
		table.String("connection")
		table.String("queue")
		table.LongText("payload")
		table.LongText("error")
		table.Timestamp("failed_at")

		table.Index("connection", "queue", "failed_at")
	})
}
