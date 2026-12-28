package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja dos mascotas de Juan Perez sin duplicar
func TestPetsSeederCreatesTheBaseRecords(t *testing.T) {
	client := tests.New(t)

	client.Seed("pets").Seed("pets")

	client.AssertDatabaseCount("pets", 59)
	client.AssertDatabaseHas("pets", db.Values{"name": "ROCKY", "species": "perro", "status": "activa"})
	client.AssertDatabaseHas("pets", db.Values{"name": "TORNADO", "species": "caballo", "status": "activa"})
	client.AssertDatabaseHas("pets", db.Values{"name": "TOMAS", "species": "tortuga", "status": "activa"})
	client.AssertDatabaseHas("pets", db.Values{
		"name":    "LUNA",
		"species": "perro",
		"sex":     "hembra",
		"status":  "activa",
	})
	client.AssertDatabaseHas("pets", db.Values{
		"name":    "MICHI",
		"species": "gato",
		"sex":     "macho",
		"status":  "activa",
	})
}
