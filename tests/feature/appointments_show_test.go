package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin ve cualquier cita
func TestAdminsCanSeeAnyAppointment(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	appointment := client.Create(factories.Appointment)

	client.WithToken(token).
		GetJSON("/api/v1/appointments/"+appointment.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", appointment.ID.String())
}

// El veterinario ve su propia cita
func TestVetsCanSeeTheirOwnAppointments(t *testing.T) {
	client := tests.New(t)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, profile, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		GetJSON("/api/v1/appointments/" + appointment.ID.String()).
		AssertOK()
}

// El propietario ve la cita de su mascota
func TestOwnersCanSeeTheirPetsAppointments(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	pet := client.Create(factories.Pet.For("owner", party))
	veterinarian := client.Create(factories.Veterinarian)
	appointment := createAppointment(t, client, pet, veterinarian, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		GetJSON("/api/v1/appointments/" + appointment.ID.String()).
		AssertOK()
}

// La cita de otro veterinario responde 404
func TestVetsCannotSeeOtherVetsAppointments(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)
	appointment := createAppointment(t, client, pet, other, "2026-12-15T10:00:00-05:00", "2026-12-15T10:30:00-05:00", models.AppointmentProgramada)

	client.WithToken(token).
		GetJSON("/api/v1/appointments/"+appointment.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// La cita de una mascota ajena responde 404
func TestOwnersCannotSeeOtherPetsAppointments(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	appointment := client.Create(factories.Appointment)

	client.WithToken(token).
		GetJSON("/api/v1/appointments/"+appointment.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver una cita
func TestAppointmentsShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	appointment := client.Create(factories.Appointment)

	client.GetJSON("/api/v1/appointments/"+appointment.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
