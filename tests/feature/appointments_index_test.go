package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin lista todas las citas
func TestAdminsCanListAllAppointments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.Create(factories.Appointment)
	client.Create(factories.Appointment)

	client.WithToken(token).
		GetJSON("/api/v1/appointments").
		AssertOK().
		AssertJSONCount("data", 2)
}

// El veterinario solo ve su agenda
func TestVetsOnlySeeTheirAgenda(t *testing.T) {
	client := tests.New(t)
	_, token, ownProfile := vetWithProfile(t, client)
	otherProfile := client.Create(factories.Veterinarian)

	createAppointment(t, client, client.Create(factories.Pet), ownProfile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	createAppointment(t, client, client.Create(factories.Pet), otherProfile, "2026-12-15T11:00:00-05:00", "2026-12-15T11:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		GetJSON("/api/v1/appointments").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.veterinarian_id", ownProfile.ID.String())
}

// El propietario solo ve las citas de sus mascotas
func TestOwnersOnlySeeTheirPetsAppointments(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	veterinarian := client.Create(factories.Veterinarian)
	ownPet := client.Create(factories.Pet.For("owner", party))
	otherPet := client.Create(factories.Pet)

	createAppointment(t, client, ownPet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	createAppointment(t, client, otherPet, veterinarian, "2026-12-15T11:00:00-05:00", "2026-12-15T11:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		GetJSON("/api/v1/appointments").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.pet_id", ownPet.ID.String())
}

// El listado se puede filtrar por estado
func TestAppointmentsCanBeFilteredByStatus(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.Create(factories.Appointment)
	client.Create(factories.Appointment.State(factories.CompletedAppointment))

	client.WithToken(token).
		GetJSON("/api/v1/appointments?status=completada").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.status", "completada")

	client.WithToken(token).
		GetJSON("/api/v1/appointments?status=perdida").
		AssertUnprocessable().
		AssertJSONPath("message", "El estado de la cita no es válido")
}

// El listado se puede filtrar por rango de fechas
func TestAppointmentsCanBeFilteredByDateRange(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	createAppointment(t, client, pet, veterinarian, "2026-12-20T10:00:00-05:00", "2026-12-20T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		GetJSON("/api/v1/appointments?from=2026-12-16&to=2026-12-21").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.start_at", "2026-12-20T10:00:00-05:00")

	client.WithToken(token).
		GetJSON("/api/v1/appointments?from=2026-12-15&to=2026-12-15").
		AssertOK().
		AssertJSONCount("data", 1)

	client.WithToken(token).
		GetJSON("/api/v1/appointments?from=2026-12-21&to=2026-12-15").
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha inicial no puede ser mayor que la fecha final")

	client.WithToken(token).
		GetJSON("/api/v1/appointments?from=mal").
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha inicial no es válida")
}

// Sin token no se puede listar
func TestAppointmentsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/appointments").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
