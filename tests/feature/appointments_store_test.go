package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
)

// El admin agenda para cualquier mascota y veterinario
func TestAdminsCanCreateAppointments(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertCreated().
		AssertJSONPath("data.pet_id", pet.ID.String()).
		AssertJSONPath("data.veterinarian_id", veterinarian.ID.String()).
		AssertJSONPath("data.reason", "CONSULTA GENERAL").
		AssertJSONPath("data.status", "programada").
		AssertJSONPath("data.start_at", "2026-12-15T10:00:00-05:00")
}

// El veterinario agenda solo en su propia agenda
func TestVetsCanCreateAppointmentsForThemselves(t *testing.T) {
	client := appointmentClient(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			profile.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertCreated()
}

// El veterinario no puede agendar para otro veterinario
func TestVetsCannotCreateAppointmentsForOtherVets(t *testing.T) {
	client := appointmentClient(t)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			other.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes agendar en tu propia agenda")
}

// El propietario agenda para sus mascotas
func TestOwnersCanCreateAppointmentsForTheirPets(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertCreated().
		AssertJSONPath("data.pet_id", pet.ID.String())
}

// El propietario no puede agendar para una mascota ajena
func TestOwnersCannotCreateAppointmentsForOtherPets(t *testing.T) {
	client := appointmentClient(t)
	_, token, _ := ownerUser(t, client)
	otherPet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			otherPet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Dos citas del mismo veterinario no se pueden cruzar
func TestAppointmentsRejectOverlaps(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:15:00-05:00",
			"2026-12-15T10:45:00-05:00",
		)).
		AssertConflict().
		AssertJSONPath("message", "El veterinario ya tiene una cita en ese horario")
}

// Las citas pegadas se permiten
func TestAppointmentsAllowAdjacentSlots(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:30:00-05:00",
			"2026-12-15T11:00:00-05:00",
		)).
		AssertCreated()
}

// Otro veterinario puede tener cita a la misma hora con otra mascota
func TestAppointmentsAllowAnotherVetAtTheSameTime(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	otherPet := client.Create(factories.Pet)
	first := client.Create(factories.Veterinarian)
	second := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, first, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			otherPet.ID.String(),
			second.ID.String(),
			"2026-12-15T10:15:00-05:00",
			"2026-12-15T10:45:00-05:00",
		)).
		AssertCreated()
}

// Una mascota no puede quedar agendada con dos veterinarios a la misma hora
func TestAppointmentsRejectPetOverlaps(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	first := client.Create(factories.Veterinarian)
	second := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, first, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			second.ID.String(),
			"2026-12-15T10:15:00-05:00",
			"2026-12-15T10:45:00-05:00",
		)).
		AssertConflict().
		AssertJSONPath("message", "La mascota ya tiene una cita en ese horario")
}

// La cita no puede terminar antes de empezar
func TestAppointmentsRejectInvalidRange(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:30:00-05:00",
			"2026-12-15T10:00:00-05:00",
		)).
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha de fin debe ser mayor que la fecha de inicio")
}

// La cita no puede durar mas de cuatro horas
func TestAppointmentsRejectLongDurations(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T08:00:00-05:00",
			"2026-12-15T12:30:00-05:00",
		)).
		AssertUnprocessable().
		AssertJSONPath("message", "La cita no puede durar más de 4 horas")
}

// Una mascota inactiva no se puede agendar
func TestAppointmentsRejectInactivePets(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet.State(factories.InactivePet))
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertConflict().
		AssertJSONPath("message", "La mascota no está activa")
}

// Un veterinario inactivo no se puede agendar
func TestAppointmentsRejectInactiveVets(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian.State(factories.InactiveVeterinarian))

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-15T10:00:00-05:00",
			"2026-12-15T10:30:00-05:00",
		)).
		AssertUnprocessable().
		AssertJSONPath("message", "El veterinario no existe o no está activo")
}

// El propietario no puede agendar en el pasado
func TestOwnersCannotCreateAppointmentsInThePast(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-01T10:00:00-05:00",
			"2026-12-01T10:30:00-05:00",
		)).
		AssertUnprocessable().
		AssertJSONPath("message", "No puedes agendar una cita en el pasado")
}

// El admin si puede registrar una cita pasada
func TestAdminsCanCreateAppointmentsInThePast(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PostJSON("/api/v1/appointments", appointmentPayload(
			pet.ID.String(),
			veterinarian.ID.String(),
			"2026-12-01T10:00:00-05:00",
			"2026-12-01T10:30:00-05:00",
		)).
		AssertCreated()
}

// Sin token no se puede agendar
func TestAppointmentsStoreRequiresAuthentication(t *testing.T) {
	client := appointmentClient(t)

	client.PostJSON("/api/v1/appointments", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
