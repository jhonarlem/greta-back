package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los usuarios usan UUID v7 como llave primaria
// Es un UUID ordenable por tiempo y eso evita que los indices se vuelvan lentos con el crecimiento
// El rol y la bandera is_active se guardan aqui porque son la base para el control de acceso
func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.Enum("role", "admin", "veterinario", "propietario").Default("propietario")
		table.Boolean("is_active").Default(true)
		table.RememberToken()
		table.Timestamps()

		table.Index("role", "is_active")
	})
}
