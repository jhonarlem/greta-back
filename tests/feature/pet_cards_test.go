package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
)

// El carne calcula vigente proxima vencida y sin programar
func TestPetCardCalculatesNextDoseStatuses(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC))
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createPreventiveTreatment(t, client, pet, veterinarian, "2026-11-20", "2026-12-20")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-10-01", "2026-11-01")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-09-01", "")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-06-15", "2027-06-15")

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/card").
		AssertOK().
		AssertJSONPath("data.pet.id", pet.ID.String()).
		AssertJSONCount("data.treatments", 4).
		AssertJSONPath("data.treatments.0.status", "proxima").
		AssertJSONPath("data.treatments.0.days_until_next_dose", 12).
		AssertJSONPath("data.treatments.1.status", "vencida").
		AssertJSONPath("data.treatments.1.days_until_next_dose", -37).
		AssertJSONPath("data.treatments.2.status", "sin_programar").
		AssertJSONPath("data.treatments.2.days_until_next_dose", nil).
		AssertJSONPath("data.treatments.3.status", "vigente").
		AssertJSONPath("data.treatments.3.days_until_next_dose", 189)
}

// El veterinario ve el carne de cualquier mascota
func TestVetsCanSeeAnyPetCard(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/card").
		AssertOK().
		AssertJSONPath("data.pet.id", pet.ID.String())
}

// El propietario ve el carne de su mascota
func TestOwnersCanSeeTheirPetsCard(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/card").
		AssertOK().
		AssertJSONPath("data.pet.id", pet.ID.String())
}

// El carne de otra mascota responde 404
func TestOwnersCannotSeeOtherPetsCard(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/card").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Una mascota inexistente responde 404
func TestPetCardReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/pets/00000000-0000-0000-0000-000000000000/card").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver el carne
func TestPetCardRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	pet := client.Create(factories.Pet)

	client.GetJSON("/api/v1/pets/"+pet.ID.String()+"/card").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
