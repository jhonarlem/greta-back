package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin actualiza los datos de una mascota
func TestAdminsCanUpdatePets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"name":    "rocky",
			"species": "gato",
			"status":  "fallecida",
			"color":   "negro",
		}).
		AssertOK().
		AssertJSONPath("data.name", "ROCKY").
		AssertJSONPath("data.species", "gato").
		AssertJSONPath("data.status", "fallecida").
		AssertJSONPath("data.color", "NEGRO")

	client.AssertDatabaseHas("pets", db.Values{
		"id":     pet.ID,
		"name":   "ROCKY",
		"status": "fallecida",
	})
}

// El veterinario tambien puede actualizar
func TestVetsCanUpdatePets(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"current_weight_kg": 18.75,
		}).
		AssertOK().
		AssertJSONPath("data.current_weight_kg", "18.75")
}

// El propietario actualiza sus propias mascotas
func TestOwnersCanUpdateTheirPets(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"name": "luna nueva",
		}).
		AssertOK().
		AssertJSONPath("data.name", "LUNA NUEVA")
}

// La mascota de otro propietario responde 404
func TestOwnersCannotUpdateOtherPets(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	other := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+other.ID.String(), map[string]any{
			"name": "cambiada",
		}).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Un estado desconocido responde en español
func TestPetsUpdateRejectsInvalidStatus(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"status": "perdida",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El estado debe ser activa, inactiva o fallecida")
}

// El microchip repetido falla pero el propio no molesta
func TestPetsUpdateRejectsDuplicateMicrochip(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	microchip := "MCH-100"
	otherMicrochip := "MCH-200"

	pet := client.Create(factories.Pet, func(pet *models.Pet) {
		pet.MicrochipNumber = &microchip
	})
	client.Create(factories.Pet, func(pet *models.Pet) {
		pet.MicrochipNumber = &otherMicrochip
	})

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"microchip_number": microchip,
		}).
		AssertOK()

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"microchip_number": otherMicrochip,
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El número de microchip ya está registrado")
}

// Una mascota inexistente responde 404
func TestPetsUpdateReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/00000000-0000-0000-0000-000000000000", map[string]any{
			"name": "nadie",
		}).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// El admin puede reasignar la mascota a otro propietario
func TestAdminsCanReassignPetOwner(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	oldOwner := client.Create(factories.ThirdParty)
	newOwner := client.Create(factories.ThirdParty)
	pet := client.Create(factories.Pet.For("owner", oldOwner))

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"owner_id": newOwner.ID.String(),
		}).
		AssertOK().
		AssertJSONPath("data.owner_id", newOwner.ID.String()).
		AssertJSONPath("data.owner_name", newOwner.Name)
}

// El veterinario no puede reasignar el propietario
func TestVetsCannotReassignPetOwner(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	newOwner := client.Create(factories.ThirdParty)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"owner_id": newOwner.ID.String(),
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo el administrador puede cambiar el propietario")
}

// El propietario tampoco puede reasignar su mascota
func TestOwnersCannotReassignPetOwner(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	newOwner := client.Create(factories.ThirdParty)
	pet := client.Create(factories.Pet.For("owner", party))

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"owner_id": newOwner.ID.String(),
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo el administrador puede cambiar el propietario")
}

// El nuevo dueño tiene que ser un propietario activo
func TestPetsReassignRequiresAnOwnerThirdParty(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	supplier := client.Create(factories.ThirdParty, func(party *models.ThirdParty) {
		party.IsOwner = false
		party.IsSupplier = true
	})

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"owner_id": supplier.ID.String(),
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El propietario no existe o no está activo")
}

// El estado fallecida se marca con el PATCH normal
func TestAdminsCanMarkPetsAsDeceased(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"status": "fallecida",
		}).
		AssertOK().
		AssertJSONPath("data.status", "fallecida")
}

// Una mascota fallecida ya no se puede editar
func TestDeceasedPetsCannotBeUpdated(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet.State(factories.DeceasedPet))

	client.WithToken(token).
		PatchJSON("/api/v1/pets/"+pet.ID.String(), map[string]any{
			"name": "cambiada",
		}).
		AssertConflict().
		AssertJSONPath("message", "La mascota está fallecida y no se puede editar")
}
