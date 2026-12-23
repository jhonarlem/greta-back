package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
)

// El propietario consulta disponibilidad sin ver la agenda completa
func TestAppointmentAvailabilityHidesOccupiedSlotsFromOwners(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	ownPet := client.Create(factories.Pet.For("owner", party))
	otherPet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)

	createAppointment(
		t,
		client,
		otherPet,
		veterinarian,
		"2026-12-16T10:00:00-05:00",
		"2026-12-16T10:30:00-05:00",
		"programada",
	)

	client.WithToken(token).
		GetJSON(fmt.Sprintf(
			"/api/v1/appointments/availability?date=2026-12-16&veterinarian_id=%s&pet_id=%s",
			veterinarian.ID,
			ownPet.ID,
		)).
		AssertOK().
		AssertJSONPath("data.date", "2026-12-16").
		AssertJSONPath("data.veterinarian_id", veterinarian.ID.String()).
		AssertJSONCount("data.available_times", 19).
		AssertJSONPath("data.available_times.0", "08:00").
		AssertJSONPath("data.available_times.3", "09:30").
		AssertJSONPath("data.available_times.4", "10:30")
}

// La disponibilidad tambien descuenta las citas de la mascota seleccionada
func TestAppointmentAvailabilityHidesPetOverlap(t *testing.T) {
	client := appointmentClient(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	firstVet := client.Create(factories.Veterinarian)
	secondVet := client.Create(factories.Veterinarian)

	createAppointment(
		t,
		client,
		pet,
		firstVet,
		"2026-12-16T11:00:00-05:00",
		"2026-12-16T11:30:00-05:00",
		"programada",
	)

	client.WithToken(token).
		GetJSON(fmt.Sprintf(
			"/api/v1/appointments/availability?date=2026-12-16&veterinarian_id=%s&pet_id=%s",
			secondVet.ID,
			pet.ID,
		)).
		AssertOK().
		AssertJSONCount("data.available_times", 19).
		AssertJSONPath("data.available_times.5", "10:30").
		AssertJSONPath("data.available_times.6", "11:30")
}

// Al editar, la cita actual no bloquea su propio horario
func TestAppointmentAvailabilityExcludesCurrentAppointment(t *testing.T) {
	client := appointmentClient(t)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)
	appointment := createAppointment(
		t,
		client,
		pet,
		veterinarian,
		"2026-12-16T10:00:00-05:00",
		"2026-12-16T10:30:00-05:00",
		"programada",
	)

	client.WithToken(token).
		GetJSON(fmt.Sprintf(
			"/api/v1/appointments/availability?date=2026-12-16&veterinarian_id=%s&exclude_appointment_id=%s",
			veterinarian.ID,
			appointment.ID,
		)).
		AssertOK().
		AssertJSONCount("data.available_times", 20).
		AssertJSONPath("data.available_times.4", "10:00")
}

// Las horas pasadas del dia no se ofrecen a usuarios distintos del admin
func TestAppointmentAvailabilityFiltersPastSlotsForNonAdmins(t *testing.T) {
	client := appointmentClient(t)
	_, token, _ := ownerUser(t, client)
	veterinarian := client.Create(factories.Veterinarian)

	client.WithToken(token).
		GetJSON(fmt.Sprintf(
			"/api/v1/appointments/availability?date=2026-12-15&veterinarian_id=%s",
			veterinarian.ID,
		)).
		AssertOK().
		AssertJSONCount("data.available_times", 18).
		AssertJSONPath("data.available_times.0", "09:00")
}

// Valida parametros y respeta el alcance de mascotas y veterinarios
func TestAppointmentAvailabilityValidatesScope(t *testing.T) {
	client := appointmentClient(t)
	_, ownerToken, _ := ownerUser(t, client)
	_, vetToken, ownProfile := vetWithProfile(t, client)
	otherPet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)
	otherVet := client.Create(factories.Veterinarian)

	client.WithToken(ownerToken).
		GetJSON("/api/v1/appointments/availability?date=mal&veterinarian_id="+veterinarian.ID.String()).
		AssertUnprocessable().
		AssertJSONPath("message", "La fecha de la cita no es válida")

	client.WithToken(ownerToken).
		GetJSON("/api/v1/appointments/availability?date=2026-12-16").
		AssertUnprocessable().
		AssertJSONPath("message", "El veterinario es obligatorio")

	client.WithToken(ownerToken).
		GetJSON(fmt.Sprintf(
			"/api/v1/appointments/availability?date=2026-12-16&veterinarian_id=%s&pet_id=%s",
			veterinarian.ID,
			otherPet.ID,
		)).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")

	client.WithToken(vetToken).
		GetJSON("/api/v1/appointments/availability?date=2026-12-16&veterinarian_id="+otherVet.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes agendar en tu propia agenda")

	client.WithToken(vetToken).
		GetJSON("/api/v1/appointments/availability?date=2026-12-16&veterinarian_id="+ownProfile.ID.String()).
		AssertOK().
		AssertJSONCount("data.available_times", 20)
}
