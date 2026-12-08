package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Una cita nace programada con mascota y veterinario
func TestAppointmentFactoryCreatesAScheduledAppointment(t *testing.T) {
	client := tests.New(t)
	appointment := client.Create(factories.Appointment)

	if appointment.ID == uuid.Nil() {
		t.Fatal("la cita quedo sin id")
	}
	if version := appointment.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if appointment.Status != models.AppointmentProgramada {
		t.Fatalf("se esperaba estado programada y llego %s", appointment.Status)
	}
	if !appointment.EndAt.After(appointment.StartAt) {
		t.Fatal("la fecha de fin deberia ser mayor que la de inicio")
	}
	if appointment.PetID == uuid.Nil() || appointment.VeterinarianID == uuid.Nil() {
		t.Fatal("la cita quedo sin mascota o sin veterinario")
	}
}

// La factory permite los otros estados
func TestAppointmentFactorySupportsStatuses(t *testing.T) {
	client := tests.New(t)

	if got := client.Create(factories.Appointment.State(factories.CompletedAppointment)).Status; got != models.AppointmentCompletada {
		t.Fatalf("se esperaba completada y llego %s", got)
	}
	if got := client.Create(factories.Appointment.State(factories.CancelledAppointment)).Status; got != models.AppointmentCancelada {
		t.Fatalf("se esperaba cancelada y llego %s", got)
	}
	if got := client.Create(factories.Appointment.State(factories.NoShowAppointment)).Status; got != models.AppointmentNoAsistio {
		t.Fatalf("se esperaba no_asistio y llego %s", got)
	}
}
