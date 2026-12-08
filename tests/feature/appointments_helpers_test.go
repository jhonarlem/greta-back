package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func appointmentPayload(petID, veterinarianID, startAt, endAt string) map[string]any {
	return map[string]any{
		"pet_id":          petID,
		"veterinarian_id": veterinarianID,
		"start_at":        startAt,
		"end_at":          endAt,
		"reason":          "consulta general",
	}
}

// createAppointment crea una cita con hora fija para probar solapamientos
func createAppointment(
	t *testing.T,
	client *laraveltest.Client,
	pet models.Pet,
	veterinarian models.Veterinarian,
	startAt, endAt string,
	status models.AppointmentStatus,
) models.Appointment {
	t.Helper()

	start, err := time.Parse(time.RFC3339, startAt)
	if err != nil {
		t.Fatalf("fecha de inicio invalida: %v", err)
	}
	end, err := time.Parse(time.RFC3339, endAt)
	if err != nil {
		t.Fatalf("fecha de fin invalida: %v", err)
	}

	return client.Create(
		factories.Appointment.For("pet", pet).For("veterinarian", veterinarian),
		func(appointment *models.Appointment) {
			appointment.StartAt = start
			appointment.EndAt = end
			appointment.Status = status
		},
	)
}
