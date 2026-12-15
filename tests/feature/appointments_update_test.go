package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

// El admin reprograma una cita
func TestAdminsCanRescheduleAppointments(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"start_at": "2026-12-16T09:00:00-05:00",
			"end_at":   "2026-12-16T09:30:00-05:00",
			"reason":   "control",
		}).
		AssertOK().
		AssertJSONPath("data.start_at", "2026-12-16T09:00:00-05:00").
		AssertJSONPath("data.reason", "CONTROL")

	client.AssertDatabaseHas("appointments", db.Values{
		"id":     appointment.ID,
		"reason": "CONTROL",
	})
}

// El veterinario reprograma sus propias citas
func TestVetsCanRescheduleTheirAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"start_at": "2026-12-15T15:00:00-05:00",
			"end_at":   "2026-12-15T15:30:00-05:00",
		}).
		AssertOK().
		AssertJSONPath("data.start_at", "2026-12-15T15:00:00-05:00")
}

// El propietario solo puede cancelar su cita programada
func TestOwnersCanCancelTheirScheduledAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)
	appointment := createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"status": "cancelada",
		}).
		AssertOK().
		AssertJSONPath("data.status", "cancelada")
}

// El propietario no puede reprogramar
func TestOwnersCannotRescheduleAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)
	appointment := createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"start_at": "2026-12-15T11:00:00-05:00",
			"end_at":   "2026-12-15T11:30:00-05:00",
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes cancelar tu cita")
}

// No se puede saltar de programada a completada
func TestAppointmentsRejectInvalidTransitions(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"status": "completada",
		}).
		AssertConflict().
		AssertJSONPath("message", "El cambio de estado de la cita no es válido")
}

// Una cita cerrada no se vuelve a mover
func TestAppointmentsRejectChangesOnTerminalStates(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment.State(factories.CompletedAppointment))

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"status": "cancelada",
		}).
		AssertConflict().
		AssertJSONPath("message", "La cita ya está cerrada")
}

// Reprogramar tampoco puede cruzar otra cita del veterinario
func TestAppointmentsRejectOverlapOnReschedule(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	second := createAppointment(t, client, pet, veterinarian, "2026-12-15T11:00:00-05:00", "2026-12-15T11:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+second.ID.String(), map[string]any{
			"start_at": "2026-12-15T10:15:00-05:00",
			"end_at":   "2026-12-15T10:45:00-05:00",
		}).
		AssertConflict().
		AssertJSONPath("message", "El veterinario ya tiene una cita en ese horario")
}

// La cita no choca consigo misma al reprogramarse en el mismo horario
func TestAppointmentsCanKeepTheirOwnSlot(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)
	appointment := createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"start_at": "2026-12-15T10:00:00-05:00",
			"end_at":   "2026-12-15T10:30:00-05:00",
		}).
		AssertOK()
}

// El veterinario no puede tocar citas de otro
func TestVetsCannotUpdateOtherVetsAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, other, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"reason": "otra cosa",
		}).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// El admin puede reasignar el veterinario y la mascota
func TestAdminsCanReassignAppointments(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment)
	newVeterinarian := client.Create(factories.Veterinarian)
	newPet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"veterinarian_id": newVeterinarian.ID.String(),
		}).
		AssertOK().
		AssertJSONPath("data.veterinarian_id", newVeterinarian.ID.String())

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"pet_id": newPet.ID.String(),
		}).
		AssertOK().
		AssertJSONPath("data.pet_id", newPet.ID.String())
}

// El veterinario no puede reasignar una cita
func TestVetsCannotReassignAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, profile := vetWithProfile(t, client)
	appointment := createAppointment(t, client, client.Create(factories.Pet), profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	newVeterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"veterinarian_id": newVeterinarian.ID.String(),
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo el administrador puede reasignar la cita")
}

// El propietario tampoco puede reasignar
func TestOwnersCannotReassignAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)
	appointment := createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	otherPet := client.Create(factories.Pet)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"pet_id": otherPet.ID.String(),
		}).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes cancelar tu cita")
}

// No se puede reasignar a un veterinario inactivo
func TestAppointmentsReassignRejectsInactiveVets(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment)
	inactive := client.Create(factories.Veterinarian.State(factories.InactiveVeterinarian))

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"veterinarian_id": inactive.ID.String(),
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El veterinario no existe o no está activo")
}

// No se puede reasignar a una mascota inactiva
func TestAppointmentsReassignRejectsInactivePets(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment)
	inactive := client.Create(factories.Pet.State(factories.InactivePet))

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"pet_id": inactive.ID.String(),
		}).
		AssertConflict().
		AssertJSONPath("message", "La mascota no está activa")
}

// Una cita cerrada no se puede reasignar
func TestAppointmentsReassignRejectsTerminalStates(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment.State(factories.CompletedAppointment))
	newVeterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"veterinarian_id": newVeterinarian.ID.String(),
		}).
		AssertConflict().
		AssertJSONPath("message", "La cita ya está cerrada")
}

// Reprogramar tambien respeta el cruce de la mascota
func TestAppointmentsRejectPetOverlapOnReschedule(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	firstVet := client.Create(factories.Veterinarian)
	secondVet := client.Create(factories.Veterinarian)

	createAppointment(t, client, pet, firstVet, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)
	second := createAppointment(t, client, pet, secondVet, "2026-12-15T11:00:00-05:00", "2026-12-15T11:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+second.ID.String(), map[string]any{
			"start_at": "2026-12-15T10:15:00-05:00",
			"end_at":   "2026-12-15T10:45:00-05:00",
		}).
		AssertConflict().
		AssertJSONPath("message", "La mascota ya tiene una cita en ese horario")
}

// El veterinario no puede reprogramar en el pasado
func TestVetsCannotRescheduleToThePast(t *testing.T) {
	client := appointmentClient(t)
	_, token, profile := vetWithProfile(t, client)
	appointment := createAppointment(t, client, client.Create(factories.Pet), profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"start_at": "2026-12-01T10:00:00-05:00",
			"end_at":   "2026-12-01T10:30:00-05:00",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "No puedes agendar una cita en el pasado")
}

// El propietario no puede tocar citas de mascotas ajenas
func TestOwnersCannotUpdateOtherPetsAppointments(t *testing.T) {
	client := appointmentClient(t)
	_, token, _ := ownerUser(t, client)
	appointment := client.Create(factories.Appointment)

	client.WithToken(token).
		PatchJSON("/api/v1/appointments/"+appointment.ID.String(), map[string]any{
			"status": "cancelada",
		}).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}
