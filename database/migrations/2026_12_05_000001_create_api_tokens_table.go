package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los tokens de la API se guardan hasheados para que una fuga de la base no entregue accesos
// El token real solo se muestra una vez cuando el usuario hace login
// La expiracion y la revocacion nos dejan cerrar sesiones sin tocar el usuario
func createAPITokensTable(ctx context.Context) error {
	return schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").References("users").RestrictOnDelete()
		table.String("name").Default("default")
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()

		table.Index("user_id")
	})
}
