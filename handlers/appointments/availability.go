package appointments

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
)

const (
	clinicStartHour = 8
	clinicEndHour   = 18
	slotDuration    = 30 * time.Minute
)

type AvailabilityRequest struct {
	Date                 string `json:"date"`
	VeterinarianID       string `json:"veterinarian_id"`
	PetID                string `json:"pet_id"`
	ExcludeAppointmentID string `json:"exclude_appointment_id"`
}

type availabilityResponse struct {
	Date           string    `json:"date"`
	VeterinarianID uuid.UUID `json:"veterinarian_id"`
	AvailableTimes []string  `json:"available_times"`
}

// Availability devuelve solo las horas libres del veterinario para una fecha.
// No expone citas de otros propietarios y excluye la cita actual al editar.
func Availability(r *web.Request) *web.Response {
	filters := AvailabilityRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if filters.Date == "" {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaCitaRequerida)
	}
	day, err := date.Parse(filters.Date)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaCitaInvalida)
	}

	if filters.VeterinarianID == "" {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioRequerido)
	}
	veterinarianID, err := uuid.Parse(filters.VeterinarianID)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioInvalido)
	}
	veterinarianID, fail := resolveVeterinarian(r, user, veterinarianID)
	if fail != nil {
		return fail
	}

	activeVet, err := model.Query[models.Veterinarian]().
		WhereEq("id", veterinarianID).
		WhereEq("is_active", true).
		With("user").
		First(r)
	if err != nil {
		exists, existsErr := model.Query[models.Veterinarian]().
			WhereEq("id", veterinarianID).
			WhereEq("is_active", true).
			Exists(r)
		if existsErr != nil {
			return web.Fail(existsErr)
		}
		if !exists {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
		}
		return web.Fail(err)
	}
	if activeVet.User != nil && !activeVet.User.IsActive {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
	}

	var petID uuid.UUID
	if filters.PetID != "" {
		parsed, err := uuid.Parse(filters.PetID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.MascotaInvalida)
		}
		if _, fail := resolvePet(r, user, parsed); fail != nil {
			return fail
		}
		petID = parsed
	}

	var excludeID uuid.UUID
	if filters.ExcludeAppointmentID != "" {
		parsed, err := uuid.Parse(filters.ExcludeAppointmentID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaInvalida)
		}
		appointment, err := model.Query[models.Appointment]().
			With("pet").
			WhereEq("id", parsed).
			First(r)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(r, policies.ViewAppointment(&appointment)); err != nil {
			return web.Fail(err)
		}
		excludeID = appointment.ID
	}

	location := services.From(r).Location
	dayStart := day.In(location)
	dayEnd := day.AddDays(1).In(location)

	query := model.Query[models.Appointment]().
		WhereIn("status", []models.AppointmentStatus{
			models.AppointmentProgramada,
			models.AppointmentEnAtencion,
		}).
		Where("start_at", "<", dayEnd.UTC()).
		Where("end_at", ">", dayStart.UTC()).
		WhereGroup(func(q *model.Builder[models.Appointment]) *model.Builder[models.Appointment] {
			q = q.WhereEq("veterinarian_id", veterinarianID)
			if petID != uuid.Nil() {
				q = q.OrWhereEq("pet_id", petID)
			}
			return q
		})
	if excludeID != uuid.Nil() {
		query = query.WhereNe("id", excludeID)
	}

	booked, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	availableTimes := make([]string, 0, int(
		(clinicEndHour-clinicStartHour)*time.Hour/slotDuration,
	))
	for slotStart := time.Date(
		day.Year,
		day.Month,
		day.Day,
		clinicStartHour,
		0,
		0,
		0,
		location,
	); slotStart.Hour() < clinicEndHour; slotStart = slotStart.Add(slotDuration) {
		if !user.IsAdmin() && slotStart.Before(now) {
			continue
		}
		slotEnd := slotStart.Add(slotDuration)
		occupied := false
		for _, appointment := range booked {
			if appointment.StartAt.Before(slotEnd) && appointment.EndAt.After(slotStart) {
				occupied = true
				break
			}
		}
		if !occupied {
			availableTimes = append(availableTimes, slotStart.Format("15:04"))
		}
	}

	return web.JSON(map[string]any{
		"data": availabilityResponse{
			Date:           day.String(),
			VeterinarianID: veterinarianID,
			AvailableTimes: availableTimes,
		},
	})
}
