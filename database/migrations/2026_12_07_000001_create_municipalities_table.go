package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los municipios son un catalogo de solo lectura
// api_id guarda el id original del JSON y code guarda el codigo DANE
// El id interno es UUID v7 para que las demas tablas usen el mismo tipo de llave
func createMunicipalitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "municipalities", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.BigInteger("api_id").Unique()
		table.String("code").Length(10).Unique()
		table.String("name")
		table.String("department")
		table.Timestamps()

		table.Index("department", "name")
	})
}
