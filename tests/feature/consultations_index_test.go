package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin lista todas las consultas
func TestAdminsCanListConsultations(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.Create(factories.Consultation)
	client.Create(factories.Consultation)

	client.WithToken(token).
		GetJSON("/api/v1/consultations").
		AssertOK().
		AssertJSONCount("data", 2)
}

// El veterinario tambien ve todas las consultas
func TestVetsCanListAllConsultations(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	client.Create(factories.Consultation)

	client.WithToken(token).
		GetJSON("/api/v1/consultations").
		AssertOK().
		AssertJSONCount("data", 1)
}

// El propietario solo ve las consultas de sus mascotas
func TestOwnersOnlySeeTheirPetsConsultations(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	ownPet := client.Create(factories.Pet.For("owner", party))
	otherPet := client.Create(factories.Pet)

	client.Create(factories.Consultation.For("pet", ownPet).For("veterinarian", veterinarian))
	client.Create(factories.Consultation.For("pet", otherPet).For("veterinarian", veterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/consultations").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", ownPet.ID.String())
}

// El listado se puede filtrar por mascota
func TestConsultationsCanBeFilteredByPet(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	firstPet := client.Create(factories.Pet)
	secondPet := client.Create(factories.Pet)

	client.Create(factories.Consultation.For("pet", firstPet).For("veterinarian", veterinarian))
	client.Create(factories.Consultation.For("pet", secondPet).For("veterinarian", veterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/consultations?pet_id="+firstPet.ID.String()).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", firstPet.ID.String())
}

// Sin token no se puede listar
func TestConsultationsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/consultations").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
