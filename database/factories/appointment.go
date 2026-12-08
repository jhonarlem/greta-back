package factories

import (
	"strings"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Appointment crea una cita programada de treinta minutos
// La mascota y el veterinario se crean con sus factories
var Appointment = factory.New(func(fake *factory.Faker) models.Appointment {
	start := fake.Future(48 * time.Hour)

	return models.Appointment{
		StartAt: start,
		EndAt:   start.Add(30 * time.Minute),
		Reason:  strings.ToUpper(fake.Sentence()),
		Status:  models.AppointmentProgramada,
	}
}).For("pet", Pet).For("veterinarian", Veterinarian)

func InProgressAppointment(_ *factory.Faker, appointment *models.Appointment) {
	appointment.Status = models.AppointmentEnAtencion
}

func CompletedAppointment(_ *factory.Faker, appointment *models.Appointment) {
	appointment.Status = models.AppointmentCompletada
}

func CancelledAppointment(_ *factory.Faker, appointment *models.Appointment) {
	appointment.Status = models.AppointmentCancelada
}

func NoShowAppointment(_ *factory.Faker, appointment *models.Appointment) {
	appointment.Status = models.AppointmentNoAsistio
}
