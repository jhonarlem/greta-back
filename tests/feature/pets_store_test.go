package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin crea una mascota y el texto queda normalizado
func TestAdminsCanCreatePets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)

	client.WithToken(token).
		PostJSON("/api/v1/pets", petPayload(owner.ID.String())).
		AssertCreated().
		AssertJSONPath("data.name", "LUNA").
		AssertJSONPath("data.breed", "LABRADOR").
		AssertJSONPath("data.color", "DORADO").
		AssertJSONPath("data.status", "activa").
		AssertJSONPath("data.owner_id", owner.ID.String()).
		AssertJSONPath("data.owner_name", owner.Name)
}

// El veterinario tambien puede crear mascotas
func TestVetsCanCreatePets(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	owner := client.Create(factories.ThirdParty)

	client.WithToken(token).
		PostJSON("/api/v1/pets", petPayload(owner.ID.String())).
		AssertCreated()
}

// El propietario crea la mascota a su propio nombre sin mandar owner_id
func TestOwnersCreatePetsForThemselves(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)

	payload := petPayload("")
	delete(payload, "owner_id")

	client.WithToken(token).
		PostJSON("/api/v1/pets", payload).
		AssertCreated().
		AssertJSONPath("data.owner_id", party.ID.String())
}

// Un propietario no puede crear una mascota para otro tercero
func TestOwnersCannotCreatePetsForOthers(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	other := client.Create(factories.ThirdParty)

	client.WithToken(token).
		PostJSON("/api/v1/pets", petPayload(other.ID.String())).
		AssertForbidden().
		AssertJSONPath("message", "No puedes crear mascotas para otro propietario")
}

// El admin debe mandar el propietario
func TestAdminsMustSendTheOwner(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	payload := petPayload("")
	delete(payload, "owner_id")

	client.WithToken(token).
		PostJSON("/api/v1/pets", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El propietario es obligatorio")
}

// El tercero elegido tiene que tener rol de propietario y estar activo
func TestPetsRequireAnOwnerThirdParty(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	supplier := client.Create(factories.ThirdParty, func(party *models.ThirdParty) {
		party.IsOwner = false
		party.IsSupplier = true
	})

	client.WithToken(token).
		PostJSON("/api/v1/pets", petPayload(supplier.ID.String())).
		AssertUnprocessable().
		AssertJSONPath("message", "El propietario no existe o no está activo")
}

// El microchip no se puede repetir
func TestPetsRejectDuplicateMicrochip(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)

	client.WithToken(token).
		PostJSON("/api/v1/pets", petPayload(owner.ID.String())).
		AssertCreated()

	client.WithToken(token).
		PostJSON("/api/v1/pets", petPayload(owner.ID.String())).
		AssertUnprocessable().
		AssertJSONPath("message", "El número de microchip ya está registrado")
}

// Una especie o un sexo desconocido responde en español
func TestPetsRejectInvalidEnums(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)

	payload := petPayload(owner.ID.String())
	payload["species"] = "tiburon"

	client.WithToken(token).
		PostJSON("/api/v1/pets", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La especie debe ser perro, gato, ave, conejo, reptil, hamster, cobaya, huron, tortuga, pez, cerdo, caballo, oveja, cabra, erizo u otro")

	payload = petPayload(owner.ID.String())
	payload["microchip_number"] = "MCH-002"
	payload["sex"] = "otro"

	client.WithToken(token).
		PostJSON("/api/v1/pets", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El sexo debe ser macho o hembra")
}

// La fecha de nacimiento no puede quedar en el futuro
func TestPetsRejectFutureBirthDates(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)

	payload := petPayload(owner.ID.String())
	payload["birth_date_approx"] = "2999-01-01"

	client.WithToken(token).
		PostJSON("/api/v1/pets", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha de nacimiento no puede ser futura")
}

// Sin token no se puede crear
func TestPetsStoreRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/pets", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
