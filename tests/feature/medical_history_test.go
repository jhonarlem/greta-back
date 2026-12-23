package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createHistoryConsultation(
	t *testing.T,
	client *laraveltest.Client,
	pet models.Pet,
	veterinarian models.Veterinarian,
	consultedAt time.Time,
	reason, diagnosis string,
) models.Consultation {
	t.Helper()

	return client.Create(
		factories.Consultation.For("pet", pet).For("veterinarian", veterinarian),
		func(consultation *models.Consultation) {
			consultation.ConsultedAt = consultedAt
			consultation.Reason = reason
			consultation.Diagnosis = diagnosis
		},
	)
}

func createHistoryTreatment(
	t *testing.T,
	client *laraveltest.Client,
	pet models.Pet,
	veterinarian models.Veterinarian,
	biologicalName, applicationDate, nextDoseDate string,
) models.PreventiveTreatment {
	t.Helper()

	application, err := date.Parse(applicationDate)
	if err != nil {
		t.Fatalf("fecha de aplicación inválida: %v", err)
	}

	var nextDose *date.Date
	if nextDoseDate != "" {
		parsed, err := date.Parse(nextDoseDate)
		if err != nil {
			t.Fatalf("fecha de próxima dosis inválida: %v", err)
		}
		nextDose = &parsed
	}

	return client.Create(
		factories.PreventiveTreatment.For("pet", pet).For("veterinarian", veterinarian),
		func(treatment *models.PreventiveTreatment) {
			treatment.BiologicalName = biologicalName
			treatment.ApplicationDate = application
			treatment.NextDoseDate = nextDose
		},
	)
}

// La historia mezcla consultas y preventivos de la más reciente a la más antigua
func TestPetHistoryCombinesConsultationsAndTreatments(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC))
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createHistoryConsultation(t, client, pet, veterinarian, time.Date(2026, 11, 5, 19, 30, 0, 0, time.UTC), "VACUNACION ANUAL", "PACIENTE SANO")
	createHistoryConsultation(t, client, pet, veterinarian, time.Date(2026, 3, 10, 19, 0, 0, 0, time.UTC), "CONTROL ANUAL", "PACIENTE SANO")
	createHistoryTreatment(t, client, pet, veterinarian, "VACUNA POLIVALENTE", "2026-12-01", "2026-12-20")
	createHistoryTreatment(t, client, pet, veterinarian, "VACUNA ANTIRRABICA", "2026-06-15", "2027-06-15")

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history").
		AssertOK().
		AssertJSONPath("data.pet.id", pet.ID.String()).
		AssertJSONCount("data.events", 4).
		AssertJSONPath("data.summary.consultations", 2).
		AssertJSONPath("data.summary.preventive_treatments", 2).
		AssertJSONPath("data.summary.last_consultation_at", "2026-11-05T14:30:00-05:00").
		AssertJSONPath("data.summary.last_treatment_date", "2026-12-01").
		AssertJSONPath("data.summary.next_dose_date", "2026-12-20").
		AssertJSONPath("data.summary.next_dose_status", "proxima").
		AssertJSONPath("data.events.0.type", "preventivo").
		AssertJSONPath("data.events.0.title", "VACUNA POLIVALENTE").
		AssertJSONPath("data.events.0.status", "proxima").
		AssertJSONPath("data.events.1.type", "consulta").
		AssertJSONPath("data.events.1.title", "VACUNACION ANUAL").
		AssertJSONPath("data.events.1.diagnosis", "PACIENTE SANO").
		AssertJSONPath("data.events.2.type", "preventivo").
		AssertJSONPath("data.events.3.type", "consulta")
}

// El filtro por tipo deja solo las consultas
func TestPetHistoryCanFilterConsultations(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createHistoryConsultation(t, client, pet, veterinarian, time.Date(2026, 11, 5, 19, 30, 0, 0, time.UTC), "VACUNACION ANUAL", "PACIENTE SANO")
	createHistoryTreatment(t, client, pet, veterinarian, "VACUNA POLIVALENTE", "2026-12-01", "2026-12-20")

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?type=consulta").
		AssertOK().
		AssertJSONCount("data.events", 1).
		AssertJSONPath("data.events.0.type", "consulta").
		AssertJSONPath("data.summary.consultations", 1).
		AssertJSONPath("data.summary.preventive_treatments", 0).
		AssertJSONPath("data.summary.last_treatment_date", nil).
		AssertJSONPath("data.summary.next_dose_date", nil)
}

// El filtro por tipo deja solo los preventivos
func TestPetHistoryCanFilterPreventiveTreatments(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC))
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createHistoryConsultation(t, client, pet, veterinarian, time.Date(2026, 11, 5, 19, 30, 0, 0, time.UTC), "VACUNACION ANUAL", "PACIENTE SANO")
	createHistoryTreatment(t, client, pet, veterinarian, "VACUNA POLIVALENTE", "2026-12-01", "2026-12-20")

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?type=preventivo").
		AssertOK().
		AssertJSONCount("data.events", 1).
		AssertJSONPath("data.events.0.type", "preventivo").
		AssertJSONPath("data.summary.consultations", 0).
		AssertJSONPath("data.summary.preventive_treatments", 1).
		AssertJSONPath("data.summary.last_consultation_at", nil).
		AssertJSONPath("data.summary.next_dose_status", "proxima")
}

// El rango de fechas filtra los dos tipos de evento
func TestPetHistoryCanFilterByDateRange(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC))
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createHistoryConsultation(t, client, pet, veterinarian, time.Date(2026, 11, 5, 19, 30, 0, 0, time.UTC), "VACUNACION ANUAL", "PACIENTE SANO")
	createHistoryConsultation(t, client, pet, veterinarian, time.Date(2026, 3, 10, 19, 0, 0, 0, time.UTC), "CONTROL ANUAL", "PACIENTE SANO")
	createHistoryTreatment(t, client, pet, veterinarian, "VACUNA POLIVALENTE", "2026-12-01", "2026-12-20")
	createHistoryTreatment(t, client, pet, veterinarian, "VACUNA ANTIRRABICA", "2026-06-15", "2027-06-15")

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?from=2026-11-01&to=2026-12-31").
		AssertOK().
		AssertJSONCount("data.events", 2).
		AssertJSONPath("data.events.0.type", "preventivo").
		AssertJSONPath("data.events.1.type", "consulta").
		AssertJSONPath("data.summary.consultations", 1).
		AssertJSONPath("data.summary.preventive_treatments", 1)
}

// El veterinario ve la historia de cualquier mascota
func TestVetsCanSeeAnyPetHistory(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history").
		AssertOK().
		AssertJSONPath("data.pet.id", pet.ID.String())
}

// El propietario ve la historia de su mascota
func TestOwnersCanSeeTheirPetsHistory(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history").
		AssertOK().
		AssertJSONPath("data.pet.id", pet.ID.String()).
		AssertJSONCount("data.events", 0)
}

// La historia de otra mascota responde 404
func TestOwnersCannotSeeOtherPetsHistory(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Una mascota inexistente responde 404
func TestPetHistoryReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/pets/00000000-0000-0000-0000-000000000000/history").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Un tipo que no existe responde 422
func TestPetHistoryRejectsInvalidType(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?type=examen").
		AssertUnprocessable().
		AssertJSONPath("message", "El tipo debe ser consulta o preventivo")
}

// Una fecha inicial mal formada responde 422
func TestPetHistoryRejectsInvalidFromDate(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?from=2026-13-01").
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha inicial no es válida")
}

// Un rango invertido responde 422
func TestPetHistoryRejectsReversedRange(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?from=2026-12-01&to=2026-01-01").
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha inicial no puede ser mayor que la fecha final")
}

// La historia divide los eventos en paginas
func TestPetHistoryPaginatesEvents(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	for i := 1; i <= 21; i++ {
		createHistoryTreatment(
			t,
			client,
			pet,
			veterinarian,
			fmt.Sprintf("VACUNA %02d", i),
			fmt.Sprintf("2026-11-%02d", i),
			"",
		)
	}

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?page=1").
		AssertOK().
		AssertJSONCount("data.events", 20).
		AssertJSONPath("data.current_page", 1).
		AssertJSONPath("data.last_page", 2).
		AssertJSONPath("data.per_page", 20).
		AssertJSONPath("data.total", 21)

	client.WithToken(token).
		GetJSON("/api/v1/pets/"+pet.ID.String()+"/history?page=2").
		AssertOK().
		AssertJSONCount("data.events", 1).
		AssertJSONPath("data.current_page", 2).
		AssertJSONPath("data.last_page", 2)
}

// Sin token no se puede ver la historia
func TestPetHistoryRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	pet := client.Create(factories.Pet)

	client.GetJSON("/api/v1/pets/"+pet.ID.String()+"/history").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
