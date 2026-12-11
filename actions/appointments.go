package actions

import (
	"context"
	"errors"
	"time"
	"uuid"

	"go.laravel.com/model"

	"app/models"
)

// ErrAppointmentOverlap avisa que el veterinario ya tiene una cita activa en ese rango
var ErrAppointmentOverlap = errors.New("appointment overlap")

// ErrPetAppointmentOverlap avisa que la mascota ya tiene otra cita activa en ese rango
var ErrPetAppointmentOverlap = errors.New("pet appointment overlap")

// AppointmentOverlaps busca una cita activa del veterinario que cruce el rango
// Solo bloquean las citas programadas y en atencion
// Al reprogramar se excluye la misma cita para no chocar consigo misma
func AppointmentOverlaps(ctx context.Context, veterinarianID uuid.UUID, start, end time.Time, exclude uuid.UUID) (bool, error) {
	query := model.Query[models.Appointment]().
		WhereEq("veterinarian_id", veterinarianID).
		WhereIn("status", []models.AppointmentStatus{models.AppointmentProgramada, models.AppointmentEnAtencion}).
		Where("start_at", "<", end).
		Where("end_at", ">", start)

	if exclude != uuid.Nil() {
		query = query.Where("id", "!=", exclude)
	}

	return query.Exists(ctx)
}

// PetAppointmentOverlaps busca otra cita activa de la misma mascota que cruce el rango
// Evita que una mascota quede agendada con dos veterinarios a la misma hora
func PetAppointmentOverlaps(ctx context.Context, petID uuid.UUID, start, end time.Time, exclude uuid.UUID) (bool, error) {
	query := model.Query[models.Appointment]().
		WhereEq("pet_id", petID).
		WhereIn("status", []models.AppointmentStatus{models.AppointmentProgramada, models.AppointmentEnAtencion}).
		Where("start_at", "<", end).
		Where("end_at", ">", start)

	if exclude != uuid.Nil() {
		query = query.Where("id", "!=", exclude)
	}

	return query.Exists(ctx)
}
