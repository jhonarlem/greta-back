package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
)

// Las alertas incluyen vencidas y proximas dentro de la ventana
func TestPreventiveAlertsIncludeOverdueAndUpcomingDoses(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC))
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createPreventiveTreatment(t, client, pet, veterinarian, "2026-10-01", "2026-11-01")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-11-20", "2026-12-20")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-06-15", "2027-06-15")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-09-01", "")

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/alerts?days=15").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.next_dose_date", "2026-11-01").
		AssertJSONPath("data.0.status", "vencida").
		AssertJSONPath("data.0.days_until_next_dose", -37).
		AssertJSONPath("data.1.next_dose_date", "2026-12-20").
		AssertJSONPath("data.1.status", "proxima").
		AssertJSONPath("data.1.days_until_next_dose", 12)
}

// Sin days se usa el umbral configurado
func TestPreventiveAlertsUseTheDefaultWindow(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC))
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createPreventiveTreatment(t, client, pet, veterinarian, "2026-11-20", "2026-12-20")
	createPreventiveTreatment(t, client, pet, veterinarian, "2026-06-15", "2027-06-15")

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/alerts").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", pet.ID.String())
}

// El propietario solo ve las alertas de sus mascotas
func TestOwnersOnlySeeTheirPetsPreventiveAlerts(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC))
	_, token, party := ownerUser(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	ownPet := client.Create(factories.Pet.For("owner", party))
	otherPet := client.Create(factories.Pet)

	createPreventiveTreatment(t, client, ownPet, veterinarian, "2026-11-20", "2026-12-20")
	createPreventiveTreatment(t, client, otherPet, veterinarian, "2026-11-20", "2026-12-20")

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/alerts?days=30").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", ownPet.ID.String())
}

// Un valor de days invalido responde 422
func TestPreventiveAlertsRejectInvalidDays(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/alerts?days=abc").
		AssertUnprocessable().
		AssertJSONPath("message", "Los días deben ser un número entero entre 1 y 365")

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments/alerts?days=0").
		AssertUnprocessable().
		AssertJSONPath("message", "Los días deben ser un número entero entre 1 y 365")
}

// Sin token no se pueden ver las alertas
func TestPreventiveAlertsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/preventive-treatments/alerts").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
