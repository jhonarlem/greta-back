package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Pets guarda las mascotas y apunta al tercero propietario
// El microchip es unico cuando viene y el peso debe ser mayor que cero
func createPetsTable(ctx context.Context) error {
	return schema.Create(ctx, "pets", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("owner_id").References("third_parties").RestrictOnDelete()
		table.String("name")
		table.Enum("species", "perro", "gato", "ave", "conejo", "reptil", "hamster", "cobaya", "huron", "tortuga", "pez", "cerdo", "caballo", "oveja", "cabra", "erizo", "otro")
		table.String("breed").Nullable()
		table.Enum("sex", "macho", "hembra")
		table.Date("birth_date_approx").Nullable()
		table.String("color").Nullable()
		table.Boolean("neutered").Default(false)
		table.String("microchip_number").Nullable().Unique()
		table.Decimal("current_weight_kg", 5, 2).Nullable()
		table.Enum("status", "activa", "inactiva", "fallecida").Default("activa")
		table.Timestamps()

		table.Index("owner_id")
		table.Index("status")
		table.Check("pets_weight_check", "current_weight_kg is null or current_weight_kg > 0")
	})
}
