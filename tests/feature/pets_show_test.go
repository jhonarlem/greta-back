package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin ve cualquier mascota
func TestAdminsCanSeeAnyPet(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	owner := client.Create(factories.ThirdParty)
	pet := client.Create(factories.Pet.For("owner", owner), func(pet *models.Pet) {
		pet.Name = "LUNA"
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()).
		AssertOK().
		AssertJSONPath("data.name", "LUNA").
		AssertJSONPath("data.owner_name", owner.Name)
}

// El veterinario ve cualquier mascota
func TestVetsCanSeeAnyPet(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/" + pet.ID.String()).
		AssertOK()
}

// El propietario ve la mascota de su tercero
func TestOwnersCanSeeTheirPets(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party), func(pet *models.Pet) {
		pet.Name = "LUNA"
	})

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()).
		AssertOK().
		AssertJSONPath("data.name", "LUNA")
}

// La mascota de otro propietario responde 404 para no revelar que existe
func TestOwnersCannotSeeOtherPets(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	other := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+other.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Un id inexistente responde 404
func TestPetsShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/pets/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver una mascota
func TestPetsShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	pet := client.Create(factories.Pet)

	client.GetJSON("/api/v1/pets/"+pet.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
