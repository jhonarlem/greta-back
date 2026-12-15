package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Veterinarians guarda el perfil profesional del usuario con rol veterinario
// El usuario y la tarjeta profesional son unicos para no duplicar perfiles
func createVeterinariansTable(ctx context.Context) error {
	return schema.Create(ctx, "veterinarians", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Unique().References("users").RestrictOnDelete()
		table.String("professional_card").Unique()
		table.String("specialty").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("is_active")
	})
}
