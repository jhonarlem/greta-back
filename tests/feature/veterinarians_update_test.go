package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin actualiza tarjeta especialidad y estado
func TestAdminsCanUpdateVeterinarians(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	profile := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PatchJSON("/api/v1/veterinarians/"+profile.ID.String(), map[string]any{
			"professional_card": "comvezcol-nueva",
			"specialty":         "cirugia",
			"is_active":         false,
		}).
		AssertOK().
		AssertJSONPath("data.professional_card", "COMVEZCOL-NUEVA").
		AssertJSONPath("data.specialty", "CIRUGIA").
		AssertJSONPath("data.is_active", false)

	client.AssertDatabaseHas("veterinarians", db.Values{
		"id":                profile.ID,
		"professional_card": "COMVEZCOL-NUEVA",
		"specialty":         "CIRUGIA",
		"is_active":         false,
	})
}

// El veterinario puede cambiar su propia especialidad
func TestVetsCanUpdateTheirOwnSpecialty(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/veterinarians/"+profile.ID.String(), map[string]any{
			"specialty": "oftalmologia",
		}).
		AssertOK().
		AssertJSONPath("data.specialty", "OFTALMOLOGIA")
}

// El veterinario no puede cambiar su tarjeta ni su estado
func TestVetsCannotUpdateTheirCardOrStatus(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	path := "/api/v1/veterinarians/" + profile.ID.String()

	client.WithToken(token).
		PatchJSON(path, map[string]any{
			"professional_card": "COMVEZCOL-HACK",
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes cambiar tu especialidad")

	client.WithToken(token).
		PatchJSON(path, map[string]any{
			"is_active": false,
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes cambiar tu especialidad")
}

// El veterinario no puede tocar el perfil de otro
func TestVetsCannotUpdateOtherVeterinarians(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PatchJSON("/api/v1/veterinarians/"+other.ID.String(), map[string]any{
			"specialty": "otra",
		}).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// La tarjeta nueva no puede estar repetida
func TestVeterinariansUpdateRejectsDuplicateCard(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	profile := client.Create(factories.Veterinarian, func(profile *models.Veterinarian) {
		profile.ProfessionalCard = "COMVEZCOL-UNO"
	})
	client.Create(factories.Veterinarian, func(profile *models.Veterinarian) {
		profile.ProfessionalCard = "COMVEZCOL-DOS"
	})

	client.WithToken(token).
		PatchJSON("/api/v1/veterinarians/"+profile.ID.String(), map[string]any{
			"professional_card": "COMVEZCOL-DOS",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La tarjeta profesional ya está registrada")
}

// Un veterinario inexistente responde 404
func TestVeterinariansUpdateReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/veterinarians/00000000-0000-0000-0000-000000000000", map[string]any{
			"specialty": "nadie",
		}).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}
