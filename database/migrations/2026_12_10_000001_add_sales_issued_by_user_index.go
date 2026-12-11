package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El veterinario lista sus ventas por emisor y fecha
// Este indice evita recorrer toda la tabla en ese listado
func addSalesIssuedByUserIndex(ctx context.Context) error {
	return schema.Alter(ctx, "sales", func(table *schema.Blueprint) {
		table.Index("issued_by_user_id", "created_at")
	})
}
