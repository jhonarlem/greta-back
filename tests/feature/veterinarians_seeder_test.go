package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El seeder deja el perfil del veterinario de prueba sin duplicar
func TestVeterinariansSeederCreatesTheBaseProfile(t *testing.T) {
	client := tests.New(t)

	client.Seed("veterinarians").Seed("veterinarians")

	client.AssertDatabaseCount("veterinarians", 12)
	client.AssertDatabaseHas("veterinarians", db.Values{
		"professional_card": "COMVEZCOL-12345",
		"specialty":         "MEDICINA GENERAL",
		"is_active":         true,
	})
}

// Si la tarjeta de ejemplo ya esta tomada el seeder usa una tarjeta propia
func TestVeterinariansSeederAvoidsDuplicateCards(t *testing.T) {
	client := tests.New(t)
	other := client.Create(factories.User.State(factories.Veterinario))
	client.Create(factories.Veterinarian.For("user", other), func(veterinarian *models.Veterinarian) {
		veterinarian.ProfessionalCard = "COMVEZCOL-12345"
	})

	client.Seed("veterinarians")

	user, err := model.Query[models.User]().
		WhereEq("email", "veterinario@greta.com").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se creo el usuario veterinario: %v", err)
	}

	profile, err := model.Query[models.Veterinarian]().
		WhereEq("user_id", user.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("no se creo el perfil veterinario: %v", err)
	}
	if profile.ProfessionalCard == "COMVEZCOL-12345" {
		t.Fatal("el perfil nuevo no deberia repetir la tarjeta tomada")
	}
}
