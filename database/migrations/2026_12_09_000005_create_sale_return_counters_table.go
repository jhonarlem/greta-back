package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// SaleReturnCounters guarda el consecutivo de las devoluciones
// La fila es unica y se bloquea en cada emision
func createSaleReturnCountersTable(ctx context.Context) error {
	if err := schema.Create(ctx, "sale_return_counters", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.Integer("last_number").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	now := time.Now()

	return db.Table("sale_return_counters").Insert(ctx, db.Values{
		"id":          1,
		"last_number": 0,
		"created_at":  now,
		"updated_at":  now,
	})
}
