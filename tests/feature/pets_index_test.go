package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin ve todas las mascotas con el nombre del propietario
func TestAdminsCanListAllPets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)

	client.Create(factories.Pet.For("owner", owner), func(pet *models.Pet) {
		pet.Name = "LUNA"
	})
	client.Create(factories.Pet.For("owner", owner), func(pet *models.Pet) {
		pet.Name = "MICHI"
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.name", "LUNA").
		AssertJSONPath("data.0.owner_name", owner.Name)
}

// El veterinario tambien ve todas las mascotas
func TestVetsCanListAllPets(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	owner := client.Create(factories.ThirdParty)

	client.Create(factories.Pet.For("owner", owner))

	client.WithToken(token).
		GetJSON("/api/v1/pets").
		AssertOK().
		AssertJSONCount("data", 1)
}

// El propietario solo ve las mascotas de su tercero
func TestOwnersOnlySeeTheirPets(t *testing.T) {
	client := tests.New(t)
	_, token, ownParty := ownerUser(t, client)
	otherParty := client.Create(factories.ThirdParty)

	client.Create(factories.Pet.For("owner", ownParty), func(pet *models.Pet) {
		pet.Name = "LUNA"
	})
	client.Create(factories.Pet.For("owner", otherParty), func(pet *models.Pet) {
		pet.Name = "ROCKY"
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "LUNA")
}

// Un propietario sin tercero enlazado no puede listar mascotas
func TestOwnersWithoutThirdPartyCannotListPets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tokenForUser(t, client, &user)

	client.WithToken(token).
		GetJSON("/api/v1/pets").
		AssertForbidden().
		AssertJSONPath("message", "Tu usuario no está vinculado a un propietario")
}

// El listado se puede filtrar por especie y estado
func TestPetsCanBeFilteredBySpeciesAndStatus(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)

	client.Create(factories.Pet.For("owner", owner), func(pet *models.Pet) {
		pet.Name = "LUNA"
		pet.Species = models.SpeciesPerro
		pet.Status = models.PetStatusActiva
	})
	client.Create(factories.Pet.For("owner", owner), func(pet *models.Pet) {
		pet.Name = "MICHI"
		pet.Species = models.SpeciesGato
		pet.Status = models.PetStatusInactiva
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets?species=gato").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "MICHI")

	client.WithToken(token).
		GetJSON("/api/v1/pets?status=activa").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "LUNA")
}

// El listado se puede buscar por nombre o microchip
func TestPetsCanBeSearched(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	microchip := "MCH-777"

	client.Create(factories.Pet, func(pet *models.Pet) {
		pet.Name = "LUNA"
	})
	client.Create(factories.Pet, func(pet *models.Pet) {
		pet.Name = "ROCKY"
		pet.MicrochipNumber = &microchip
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets?search=luna").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "LUNA")

	client.WithToken(token).
		GetJSON("/api/v1/pets?search=mch-777").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "ROCKY")
}

// El admin puede filtrar por propietario
func TestAdminsCanFilterPetsByOwner(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)
	other := client.Create(factories.ThirdParty)

	client.Create(factories.Pet.For("owner", owner), func(pet *models.Pet) {
		pet.Name = "LUNA"
	})
	client.Create(factories.Pet.For("owner", other), func(pet *models.Pet) {
		pet.Name = "ROCKY"
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets?owner_id="+owner.ID.String()).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "LUNA")
}

// Un filtro con enum desconocido responde en español
func TestPetsRejectUnknownFilters(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/pets?species=tiburon").
		AssertUnprocessable().
		AssertJSONPath("message", "La especie debe ser perro, gato, ave, conejo, reptil, hamster, cobaya, huron, tortuga, pez, cerdo, caballo, oveja, cabra, erizo u otro")

	client.WithToken(token).
		GetJSON("/api/v1/pets?status=perdida").
		AssertUnprocessable().
		AssertJSONPath("message", "El estado debe ser activa, inactiva o fallecida")

	client.WithToken(token).
		GetJSON("/api/v1/pets?owner_id=no-es-uuid").
		AssertUnprocessable().
		AssertJSONPath("message", "El propietario no es válido")
}

// Sin token no se puede listar mascotas
func TestPetsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/pets").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
