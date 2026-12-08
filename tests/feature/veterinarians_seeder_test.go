package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja el perfil del veterinario de prueba sin duplicar
func TestVeterinariansSeederCreatesTheBaseProfile(t *testing.T) {
	client := tests.New(t)

	client.Seed("veterinarians").Seed("veterinarians")

	client.AssertDatabaseCount("veterinarians", 1)
	client.AssertDatabaseHas("veterinarians", db.Values{
		"professional_card": "COMVEZCOL-12345",
		"specialty":         "MEDICINA GENERAL",
		"is_active":         true,
	})
}
