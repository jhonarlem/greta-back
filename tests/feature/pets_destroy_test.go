package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// El admin da de baja la mascota sin borrarla
func TestAdminsCanDeactivatePets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		DeleteJSON("/api/v1/pets/" + pet.ID.String()).
		AssertNoContent()

	client.AssertDatabaseHas("pets", db.Values{
		"id":     pet.ID,
		"status": "inactiva",
	})
}

// El veterinario no puede dar de baja
func TestVetsCannotDeletePets(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		DeleteJSON("/api/v1/pets/"+pet.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El propietario tampoco puede dar de baja
func TestOwnersCannotDeletePets(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))

	client.WithToken(token).
		DeleteJSON("/api/v1/pets/"+pet.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token no se puede dar de baja
func TestPetsDestroyRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	pet := client.Create(factories.Pet)

	client.DeleteJSON("/api/v1/pets/"+pet.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}

// Una mascota fallecida se conserva y no se puede desactivar
func TestAdminsCannotDeactivateDeceasedPets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet.State(factories.DeceasedPet))

	client.WithToken(token).
		DeleteJSON("/api/v1/pets/"+pet.ID.String()).
		AssertConflict().
		AssertJSONPath("message", "La mascota está fallecida y no se puede desactivar")

	client.AssertDatabaseHas("pets", db.Values{
		"id":     pet.ID,
		"status": "fallecida",
	})
}

// Un estado despues de la baja se puede cambiar con PATCH
func TestAdminsCanReactivatePets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet.State(factories.InactivePet))

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"status": "activa",
		}).
		AssertOK().
		AssertJSONPath("data.status", "activa")

	client.AssertDatabaseHas("pets", db.Values{
		"id":     pet.ID,
		"status": "activa",
	})
}
