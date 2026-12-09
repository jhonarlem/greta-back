package feature_test

import (
	"testing"

	"go.laravel.com/date"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin lista todos los tratamientos
func TestAdminsCanListPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.Create(factories.PreventiveTreatment)
	client.Create(factories.PreventiveTreatment)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments").
		AssertOK().
		AssertJSONCount("data", 2)
}

// El veterinario tambien ve todos los tratamientos
func TestVetsCanListAllPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	client.Create(factories.PreventiveTreatment)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments").
		AssertOK().
		AssertJSONCount("data", 1)
}

// El propietario solo ve los tratamientos de sus mascotas
func TestOwnersOnlySeeTheirPetsPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	ownPet := client.Create(factories.Pet.For("owner", party))
	otherPet := client.Create(factories.Pet)

	client.Create(factories.PreventiveTreatment.For("pet", ownPet).For("veterinarian", veterinarian))
	client.Create(factories.PreventiveTreatment.For("pet", otherPet).For("veterinarian", veterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", ownPet.ID.String())
}

// El listado se puede filtrar por mascota
func TestPreventiveTreatmentsCanBeFilteredByPet(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	firstPet := client.Create(factories.Pet)
	secondPet := client.Create(factories.Pet)

	client.Create(factories.PreventiveTreatment.For("pet", firstPet).For("veterinarian", veterinarian))
	client.Create(factories.PreventiveTreatment.For("pet", secondPet).For("veterinarian", veterinarian))

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?pet_id="+firstPet.ID.String()).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", firstPet.ID.String())
}

// El listado se puede filtrar por veterinario
func TestPreventiveTreatmentsCanBeFilteredByVeterinarian(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	firstVet := client.Create(factories.Veterinarian)
	secondVet := client.Create(factories.Veterinarian)

	client.Create(factories.PreventiveTreatment.For("pet", pet).For("veterinarian", firstVet))
	client.Create(factories.PreventiveTreatment.For("pet", pet).For("veterinarian", secondVet))

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?veterinarian_id="+firstVet.ID.String()).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.veterinarian_id", firstVet.ID.String())
}

// El listado se puede filtrar por tipo
func TestPreventiveTreatmentsCanBeFilteredByType(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)

	client.Create(factories.PreventiveTreatment.For("pet", pet).For("veterinarian", veterinarian))
	client.Create(
		factories.PreventiveTreatment.For("pet", pet).For("veterinarian", veterinarian),
		func(treatment *models.PreventiveTreatment) {
			treatment.Type = models.PreventiveTreatmentDesparasitacion
		},
	)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?type=desparasitacion").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.type", "desparasitacion")
}

// El listado se puede filtrar por rango de fechas de aplicacion
func TestPreventiveTreatmentsCanBeFilteredByDateRange(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	veterinarian := client.Create(factories.Veterinarian)

	januaryPet := client.Create(factories.Pet)
	junePet := client.Create(factories.Pet)
	decemberPet := client.Create(factories.Pet)

	client.Create(
		factories.PreventiveTreatment.For("pet", januaryPet).For("veterinarian", veterinarian),
		func(treatment *models.PreventiveTreatment) {
			treatment.ApplicationDate = date.Date{Year: 2026, Month: 1, Day: 10}
		},
	)
	client.Create(
		factories.PreventiveTreatment.For("pet", junePet).For("veterinarian", veterinarian),
		func(treatment *models.PreventiveTreatment) {
			treatment.ApplicationDate = date.Date{Year: 2026, Month: 6, Day: 10}
		},
	)
	client.Create(
		factories.PreventiveTreatment.For("pet", decemberPet).For("veterinarian", veterinarian),
		func(treatment *models.PreventiveTreatment) {
			treatment.ApplicationDate = date.Date{Year: 2026, Month: 12, Day: 10}
		},
	)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?from=2026-05-01&to=2026-07-01").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", junePet.ID.String())
}

// Un tipo que no existe responde 422
func TestPreventiveTreatmentsRejectInvalidTypeFilter(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?type=baño").
		AssertUnprocessable().
		AssertJSONPath("message", "El tipo debe ser vacuna, desparasitación u otro")
}

// Una fecha inicial mal formada responde 422
func TestPreventiveTreatmentsRejectInvalidFromDate(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?from=2026-13-01").
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha inicial no es válida")
}

// Un rango invertido responde 422
func TestPreventiveTreatmentsRejectReversedRange(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/preventive-treatments?from=2026-12-01&to=2026-01-01").
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha inicial no puede ser mayor que la fecha final")
}

// Sin token no se puede listar
func TestPreventiveTreatmentsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/preventive-treatments").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
