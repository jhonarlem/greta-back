package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Amplia las especies permitidas en mascotas para las bases ya creadas
// y mantiene la misma lista que la creacion de la tabla.
func expandPetsSpecies(ctx context.Context) error {
	return schema.Alter(ctx, "pets", func(table *schema.Blueprint) {
		table.Enum("species", "perro", "gato", "ave", "conejo", "reptil", "hamster", "cobaya", "huron", "tortuga", "pez", "cerdo", "caballo", "oveja", "cabra", "erizo", "otro").Change()
	})
}
