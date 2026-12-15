package appointments

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
)

type IndexRequest struct {
	Status         string `json:"status"`
	VeterinarianID string `json:"veterinarian_id"`
	PetID          string `json:"pet_id"`
	From           string `json:"from"`
	To             string `json:"to"`
}

type StoreRequest struct {
	PetID          uuid.UUID `json:"pet_id"`
	VeterinarianID uuid.UUID `json:"veterinarian_id"`
	StartAt        time.Time `json:"start_at"`
	EndAt          time.Time `json:"end_at"`
	Reason         string    `json:"reason" transform:"uppercase"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PetID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Pet]().Message(mensajes.MascotaNoExiste),
		).Invalid(mensajes.MascotaInvalida).Label("mascota"),
		rule.Field(&f.VeterinarianID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Veterinarian]().
				Where("is_active", true).
				Message(mensajes.VeterinarioNoActivo),
		).Invalid(mensajes.VeterinarioInvalido).Label("veterinario"),
		rule.Field(&f.StartAt,
			rule.Required.Message(mensajes.Requerido),
			rule.DateTime.Message(mensajes.FechaInicioInvalida),
		).Label("fecha de inicio"),
		rule.Field(&f.EndAt,
			rule.Required.Message(mensajes.Requerido),
			rule.DateTime.Message(mensajes.FechaFinInvalida),
			rule.After(&f.StartAt).Message(mensajes.FinMayor),
		).Label("fecha de fin"),
		rule.Field(&f.Reason,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(1000).Message(mensajes.Maximo),
		).Label("motivo"),
	)
}

type UpdateRequest struct {
	PetID          validation.Sometimes[uuid.UUID]                `json:"pet_id"`
	VeterinarianID validation.Sometimes[uuid.UUID]                `json:"veterinarian_id"`
	StartAt        validation.Sometimes[time.Time]                `json:"start_at"`
	EndAt          validation.Sometimes[time.Time]                `json:"end_at"`
	Reason         validation.Sometimes[string]                   `json:"reason" transform:"uppercase"`
	Status         validation.Sometimes[models.AppointmentStatus] `json:"status"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PetID,
			model.Exists[models.Pet]().Message(mensajes.MascotaNoExiste),
		).Invalid(mensajes.MascotaInvalida).Label("mascota"),
		rule.Field(&f.VeterinarianID,
			model.Exists[models.Veterinarian]().
				Where("is_active", true).
				Message(mensajes.VeterinarioNoActivo),
		).Invalid(mensajes.VeterinarioInvalido).Label("veterinario"),
		rule.Field(&f.StartAt, rule.DateTime.Message(mensajes.FechaInicioInvalida)).Label("fecha de inicio"),
		rule.Field(&f.EndAt, rule.DateTime.Message(mensajes.FechaFinInvalida)).Label("fecha de fin"),
		rule.Field(&f.Reason,
			rule.Required.Message(mensajes.Requerido),
			rule.Max(1000).Message(mensajes.Maximo),
		).Label("motivo"),
		rule.Field(&f.Status,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.AppointmentProgramada,
				models.AppointmentEnAtencion,
				models.AppointmentCompletada,
				models.AppointmentCancelada,
				models.AppointmentNoAsistio,
			).Message(mensajes.EstadoCitaInvalido),
		).Label("estado"),
	)
}

type appointmentResponse struct {
	ID               uuid.UUID                `json:"id"`
	PetID            uuid.UUID                `json:"pet_id"`
	PetName          string                   `json:"pet_name"`
	OwnerID          uuid.UUID                `json:"owner_id"`
	OwnerName        string                   `json:"owner_name"`
	VeterinarianID   uuid.UUID                `json:"veterinarian_id"`
	VeterinarianName string                   `json:"veterinarian_name"`
	StartAt          time.Time                `json:"start_at"`
	EndAt            time.Time                `json:"end_at"`
	Reason           string                   `json:"reason"`
	Status           models.AppointmentStatus `json:"status"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
}

func toResponse(r *web.Request, appointment models.Appointment) appointmentResponse {
	location := services.From(r).Location

	petName := ""
	ownerID := uuid.Nil()
	ownerName := ""
	if appointment.Pet != nil {
		petName = appointment.Pet.Name
		ownerID = appointment.Pet.OwnerID
		if appointment.Pet.Owner != nil {
			ownerName = appointment.Pet.Owner.Name
		}
	}

	veterinarianName := ""
	if appointment.Veterinarian != nil && appointment.Veterinarian.User != nil {
		veterinarianName = appointment.Veterinarian.User.Name
	}

	return appointmentResponse{
		ID:               appointment.ID,
		PetID:            appointment.PetID,
		PetName:          petName,
		OwnerID:          ownerID,
		OwnerName:        ownerName,
		VeterinarianID:   appointment.VeterinarianID,
		VeterinarianName: veterinarianName,
		StartAt:          appointment.StartAt.In(location),
		EndAt:            appointment.EndAt.In(location),
		Reason:           appointment.Reason,
		Status:           appointment.Status,
		CreatedAt:        appointment.CreatedAt.In(location),
		UpdatedAt:        appointment.UpdatedAt.In(location),
	}
}

// Index lista las citas segun el rol
// El admin ve todas el veterinario solo su agenda y el propietario las de sus mascotas
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnyAppointment()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Query[models.Appointment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user")

	switch {
	case user.IsVeterinario():
		veterinarian, err := actions.VeterinarianForUser(r, user)
		if err != nil {
			return web.Fail(err)
		}
		if veterinarian == nil {
			return web.Abortf(http.StatusForbidden, mensajes.VeterinarioNoVinculado)
		}
		query = query.WhereEq("veterinarian_id", veterinarian.ID)
	case user.IsPropietario():
		owner, err := actions.OwnerForUser(r, user)
		if err != nil {
			return web.Fail(err)
		}
		if owner == nil {
			return web.Abortf(http.StatusForbidden, mensajes.PropietarioNoVinculado)
		}
		query = query.WhereHas("pet", func(p *model.Builder[models.Pet]) *model.Builder[models.Pet] {
			return p.WhereEq("owner_id", owner.ID)
		})
	}

	if filters.Status != "" {
		switch models.AppointmentStatus(filters.Status) {
		case models.AppointmentProgramada, models.AppointmentEnAtencion, models.AppointmentCompletada, models.AppointmentCancelada, models.AppointmentNoAsistio:
			query = query.WhereEq("status", filters.Status)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.EstadoCitaInvalido)
		}
	}

	if filters.VeterinarianID != "" {
		veterinarianID, err := uuid.Parse(filters.VeterinarianID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioInvalido)
		}
		query = query.WhereEq("veterinarian_id", veterinarianID)
	}

	if filters.PetID != "" {
		petID, err := uuid.Parse(filters.PetID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.MascotaInvalida)
		}
		query = query.WhereEq("pet_id", petID)
	}

	location := services.From(r).Location

	var fromDate, toDate *date.Date
	if filters.From != "" {
		parsed, err := date.Parse(filters.From)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaDesdeInvalida)
		}
		fromDate = &parsed
	}
	if filters.To != "" {
		parsed, err := date.Parse(filters.To)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaHastaInvalida)
		}
		toDate = &parsed
	}
	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.RangoInvertido)
	}
	if fromDate != nil {
		query = query.Where("start_at", ">=", fromDate.In(location).UTC())
	}
	if toDate != nil {
		query = query.Where("start_at", "<", toDate.AddDays(1).In(location).UTC())
	}

	page, err := query.
		OrderBy("start_at").
		OrderBy("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(appointment models.Appointment) appointmentResponse {
		return toResponse(r, appointment)
	}))
}

// Show devuelve una cita segun el alcance del rol
func Show(r *web.Request) *web.Response {
	appointment, err := model.Query[models.Appointment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user").
		FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, appointment)})
}

// Store agenda una cita nueva
// El propietario solo puede usar sus mascotas y el veterinario solo su agenda
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	pet, fail := resolvePet(r, user, form.PetID)
	if fail != nil {
		return fail
	}
	if pet.Status != models.PetStatusActiva {
		return web.Abortf(http.StatusConflict, mensajes.MascotaNoActiva)
	}

	veterinarianID, fail := resolveVeterinarian(r, user, form.VeterinarianID)
	if fail != nil {
		return fail
	}

	veterinarian, err := model.Query[models.Veterinarian]().
		With("user").
		WhereEq("id", veterinarianID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	if veterinarian.User != nil && !veterinarian.User.IsActive {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
	}

	if fail := validateRange(form.StartAt, form.EndAt); fail != nil {
		return fail
	}
	if !user.IsAdmin() && form.StartAt.Before(date.Now(r)) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaEnElPasado)
	}

	if err := auth.Authorize(r, policies.CreateAppointment()); err != nil {
		return web.Fail(err)
	}

	appointment := models.Appointment{
		PetID:          pet.ID,
		VeterinarianID: veterinarianID,
		StartAt:        form.StartAt.UTC(),
		EndAt:          form.EndAt.UTC(),
		Reason:         form.Reason,
		Status:         models.AppointmentProgramada,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquear al veterinario serializa dos solicitudes al mismo tiempo
		if _, err := model.Query[models.Veterinarian]().
			WhereEq("id", veterinarianID).
			LockForUpdate().
			First(ctx); err != nil {
			return err
		}

		overlap, err := actions.AppointmentOverlaps(ctx, veterinarianID, appointment.StartAt, appointment.EndAt, uuid.Nil())
		if err != nil {
			return err
		}
		if overlap {
			return actions.ErrAppointmentOverlap
		}

		if _, err := model.Query[models.Pet]().
			WhereEq("id", pet.ID).
			LockForUpdate().
			First(ctx); err != nil {
			return err
		}

		petOverlap, err := actions.PetAppointmentOverlaps(ctx, pet.ID, appointment.StartAt, appointment.EndAt, uuid.Nil())
		if err != nil {
			return err
		}
		if petOverlap {
			return actions.ErrPetAppointmentOverlap
		}

		return model.Create(ctx, &appointment)
	})
	if errors.Is(err, actions.ErrAppointmentOverlap) {
		return web.Abortf(http.StatusConflict, mensajes.CitaSolapada)
	}
	if errors.Is(err, actions.ErrPetAppointmentOverlap) {
		return web.Abortf(http.StatusConflict, mensajes.MascotaCitaSolapada)
	}
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := loadAppointmentByID(r, appointment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, loaded)}).WithStatus(http.StatusCreated)
}

// Update reprograma o cambia el estado de una cita
// El propietario solo puede cancelar sus citas programadas
func Update(r *web.Request) *web.Response {
	appointment, err := model.Query[models.Appointment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user").
		FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}

	form := UpdateRequest{}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user.IsPropietario() {
		if form.StartAt.Present || form.EndAt.Present || form.Reason.Present || form.PetID.Present || form.VeterinarianID.Present {
			return web.Abortf(http.StatusForbidden, mensajes.SoloCancelarCita)
		}
		if !form.Status.Present || form.Status.Value != models.AppointmentCancelada {
			return web.Abortf(http.StatusForbidden, mensajes.SoloCancelarCita)
		}
	}

	if isTerminal(appointment.Status) {
		return web.Abortf(http.StatusConflict, mensajes.CitaCerrada)
	}

	reassign := form.PetID.Present || form.VeterinarianID.Present
	if reassign && !user.IsAdmin() {
		return web.Abortf(http.StatusForbidden, mensajes.SoloAdminReasignaCita)
	}
	if reassign && appointment.Status != models.AppointmentProgramada {
		return web.Abortf(http.StatusConflict, mensajes.SoloReasignarProgramadas)
	}

	finalStatus := appointment.Status
	if form.Status.Present {
		finalStatus = form.Status.Value
		if finalStatus != appointment.Status && !validTransition(appointment.Status, finalStatus) {
			return web.Abortf(http.StatusConflict, mensajes.TransicionInvalida)
		}
	}

	startAt := appointment.StartAt
	if form.StartAt.Present {
		startAt = form.StartAt.Value
	}
	endAt := appointment.EndAt
	if form.EndAt.Present {
		endAt = form.EndAt.Value
	}

	timeChanged := form.StartAt.Present || form.EndAt.Present
	if timeChanged && appointment.Status != models.AppointmentProgramada {
		return web.Abortf(http.StatusConflict, mensajes.SoloReprogramarProgramadas)
	}
	if form.StartAt.Present && !user.IsAdmin() && startAt.Before(date.Now(r)) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.CitaEnElPasado)
	}

	if fail := validateRange(startAt, endAt); fail != nil {
		return fail
	}

	finalPetID := appointment.PetID
	if form.PetID.Present {
		finalPetID = form.PetID.Value
	}
	finalVeterinarianID := appointment.VeterinarianID
	if form.VeterinarianID.Present {
		finalVeterinarianID = form.VeterinarianID.Value
	}

	if form.PetID.Present && finalPetID != appointment.PetID {
		pet, err := model.Find[models.Pet](r, finalPetID)
		if err != nil {
			return web.Fail(err)
		}
		if pet.Status != models.PetStatusActiva {
			return web.Abortf(http.StatusConflict, mensajes.MascotaNoActiva)
		}
	}

	if form.VeterinarianID.Present && finalVeterinarianID != appointment.VeterinarianID {
		veterinarian, err := model.Query[models.Veterinarian]().
			With("user").
			WhereEq("id", finalVeterinarianID).
			First(r)
		if err != nil {
			return web.Fail(err)
		}
		if !veterinarian.IsActive || (veterinarian.User != nil && !veterinarian.User.IsActive) {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
		}
	}

	checkOverlap := (timeChanged || reassign) &&
		(finalStatus == models.AppointmentProgramada || finalStatus == models.AppointmentEnAtencion)

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Veterinarian]().
			WhereEq("id", finalVeterinarianID).
			LockForUpdate().
			First(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.Pet]().
			WhereEq("id", finalPetID).
			LockForUpdate().
			First(ctx); err != nil {
			return err
		}

		if checkOverlap {
			overlap, err := actions.AppointmentOverlaps(
				ctx,
				finalVeterinarianID,
				startAt.UTC(),
				endAt.UTC(),
				appointment.ID,
			)
			if err != nil {
				return err
			}
			if overlap {
				return actions.ErrAppointmentOverlap
			}

			petOverlap, err := actions.PetAppointmentOverlaps(
				ctx,
				finalPetID,
				startAt.UTC(),
				endAt.UTC(),
				appointment.ID,
			)
			if err != nil {
				return err
			}
			if petOverlap {
				return actions.ErrPetAppointmentOverlap
			}
		}

		return model.Update(ctx, &appointment, db.Values{
			"pet_id":          form.PetID,
			"veterinarian_id": form.VeterinarianID,
			"start_at":        form.StartAt,
			"end_at":          form.EndAt,
			"reason":          form.Reason,
			"status":          form.Status,
		})
	})
	if errors.Is(err, actions.ErrAppointmentOverlap) {
		return web.Abortf(http.StatusConflict, mensajes.CitaSolapada)
	}
	if errors.Is(err, actions.ErrPetAppointmentOverlap) {
		return web.Abortf(http.StatusConflict, mensajes.MascotaCitaSolapada)
	}
	if err != nil {
		return web.Fail(err)
	}

	updated, err := loadAppointmentByID(r, appointment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, updated)})
}

func loadAppointmentByID(ctx context.Context, id uuid.UUID) (models.Appointment, error) {
	return model.Query[models.Appointment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user").
		WhereEq("id", id).
		First(ctx)
}

func resolvePet(ctx context.Context, user *models.User, petID uuid.UUID) (models.Pet, *web.Response) {
	pet, err := model.Find[models.Pet](ctx, petID)
	if err != nil {
		return models.Pet{}, web.Fail(err)
	}

	if user.IsPropietario() {
		owner, err := actions.OwnerForUser(ctx, user)
		if err != nil {
			return models.Pet{}, web.Fail(err)
		}
		if owner == nil {
			return models.Pet{}, web.Abortf(http.StatusForbidden, mensajes.PropietarioNoVinculado)
		}
		if pet.OwnerID != owner.ID {
			return models.Pet{}, web.Abort(http.StatusNotFound)
		}
	}

	return pet, nil
}

func resolveVeterinarian(ctx context.Context, user *models.User, veterinarianID uuid.UUID) (uuid.UUID, *web.Response) {
	if !user.IsVeterinario() {
		return veterinarianID, nil
	}

	veterinarian, err := actions.VeterinarianForUser(ctx, user)
	if err != nil {
		return uuid.Nil(), web.Fail(err)
	}
	if veterinarian == nil {
		return uuid.Nil(), web.Abortf(http.StatusForbidden, mensajes.VeterinarioNoVinculado)
	}
	if veterinarian.ID != veterinarianID {
		return uuid.Nil(), web.Abortf(http.StatusForbidden, mensajes.SoloAgendaPropia)
	}

	return veterinarian.ID, nil
}

func validateRange(startAt, endAt time.Time) *web.Response {
	if !endAt.After(startAt) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.FinMayor)
	}
	if endAt.Sub(startAt) > 4*time.Hour {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.DuracionMaxima)
	}

	return nil
}

func isTerminal(status models.AppointmentStatus) bool {
	switch status {
	case models.AppointmentCompletada, models.AppointmentCancelada, models.AppointmentNoAsistio:
		return true
	}

	return false
}

func validTransition(from, to models.AppointmentStatus) bool {
	switch from {
	case models.AppointmentProgramada:
		return to == models.AppointmentEnAtencion ||
			to == models.AppointmentCancelada ||
			to == models.AppointmentNoAsistio
	case models.AppointmentEnAtencion:
		return to == models.AppointmentCompletada
	}

	return false
}
