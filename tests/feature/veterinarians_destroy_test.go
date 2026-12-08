package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// El admin desactiva el perfil sin borrarlo
func TestAdminsCanDeactivateVeterinarians(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	profile := client.Create(factories.Veterinarian)

	client.WithToken(token).
		DeleteJSON("/api/v1/veterinarians/" + profile.ID.String()).
		AssertNoContent()

	client.AssertDatabaseHas("veterinarians", db.Values{
		"id":        profile.ID,
		"is_active": false,
	})
}

// El veterinario no puede desactivar perfiles
func TestVetsCannotDeleteVeterinarians(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)

	client.WithToken(token).
		DeleteJSON("/api/v1/veterinarians/"+profile.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El propietario tampoco puede desactivar perfiles
func TestOwnersCannotDeleteVeterinarians(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	token := tokenForUser(t, client, &owner)
	profile := client.Create(factories.Veterinarian)

	client.WithToken(token).
		DeleteJSON("/api/v1/veterinarians/"+profile.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token no se puede desactivar
func TestVeterinariansDestroyRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	profile := client.Create(factories.Veterinarian)

	client.DeleteJSON("/api/v1/veterinarians/"+profile.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
