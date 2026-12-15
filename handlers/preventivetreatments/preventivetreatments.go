package preventivetreatments

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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
	PetID          string `json:"pet_id"`
	VeterinarianID string `json:"veterinarian_id"`
	Type           string `json:"type"`
	From           string `json:"from"`
	To             string `json:"to"`
}

type StoreRequest struct {
	PetID             uuid.UUID                      `json:"pet_id"`
	ConsultationID    *uuid.UUID                     `json:"consultation_id"`
	VeterinarianID    *uuid.UUID                     `json:"veterinarian_id"`
	Type              models.PreventiveTreatmentType `json:"type"`
	ProductID         *uuid.UUID                     `json:"product_id"`
	BiologicalName    *string                        `json:"biological_name" transform:"uppercase"`
	Laboratory        *string                        `json:"laboratory" transform:"uppercase"`
	Lot               *string                        `json:"lot" transform:"uppercase"`
	ApplicationDate   date.Date                      `json:"application_date"`
	LotExpirationDate *date.Date                     `json:"lot_expiration_date"`
	NextDoseDate      *date.Date                     `json:"next_dose_date"`
	AdministeredDose  *string                        `json:"administered_dose" transform:"uppercase"`
	Notes             *string                        `json:"notes" transform:"uppercase"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PetID,
			rule.Required.Message(mensajes.Requerido),
			model.Exists[models.Pet]().Message(mensajes.MascotaNoExiste),
		).Invalid(mensajes.MascotaInvalida).Label("mascota"),
		rule.Field(&f.ConsultationID,
			model.Exists[models.Consultation]().Message(mensajes.ConsultaNoExiste),
		).Invalid(mensajes.ConsultaInvalida).Label("consulta"),
		rule.Field(&f.VeterinarianID,
			model.Exists[models.Veterinarian]().
				Where("is_active", true).
				Message(mensajes.VeterinarioNoActivo),
		).Invalid(mensajes.VeterinarioInvalido).Label("veterinario"),
		rule.Field(&f.Type,
			rule.Required.Message(mensajes.Requerido),
			rule.In(
				models.PreventiveTreatmentVacuna,
				models.PreventiveTreatmentDesparasitacion,
				models.PreventiveTreatmentOtro,
			).Message(mensajes.TipoTratamientoInvalido),
		).Invalid(mensajes.TipoTratamientoInvalido).Label("tipo"),
		rule.Field(&f.ProductID,
			model.Exists[models.Product]().
				Where("is_active", true).
				Message(mensajes.ProductoInactivo),
		).Invalid(mensajes.ProductoInvalido).Label("producto"),
		rule.Field(&f.BiologicalName,
			rule.When(f.ProductID == nil,
				rule.Required.Message(mensajes.Requerido),
			),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("nombre del biológico"),
		rule.Field(&f.Laboratory,
			rule.When(f.Type == models.PreventiveTreatmentVacuna,
				rule.Required.Message(mensajes.VacunaLaboratorioRequerido),
			),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("laboratorio"),
		rule.Field(&f.Lot,
			rule.When(f.Type == models.PreventiveTreatmentVacuna,
				rule.Required.Message(mensajes.VacunaLoteRequerido),
			),
			rule.Max(255).Message(mensajes.Maximo),
		).Label("lote"),
		rule.Field(&f.ApplicationDate,
			rule.Required.Message(mensajes.Requerido),
			rule.Date.Message(mensajes.FechaAplicacionInvalida),
		).Invalid(mensajes.FechaAplicacionInvalida).Label("fecha de aplicación"),
		rule.Field(&f.LotExpirationDate,
			rule.When(
				!f.ApplicationDate.IsZero(),
				rule.AfterOrEqual(&f.ApplicationDate).Message(mensajes.LoteVencimientoMenor),
			),
		).Invalid(mensajes.FechaVencimientoInvalida).Label("vencimiento del lote"),
		rule.Field(&f.NextDoseDate,
			rule.When(
				!f.ApplicationDate.IsZero(),
				rule.After(&f.ApplicationDate).Message(mensajes.ProximaDosisMayor),
			),
		).Invalid(mensajes.FechaProximaDosisInvalida).Label("próxima dosis"),
		rule.Field(&f.AdministeredDose, rule.Max(255).Message(mensajes.Maximo)).Label("dosis aplicada"),
		rule.Field(&f.Notes, rule.Max(2000).Message(mensajes.Maximo)).Label("observaciones"),
	)
}

type preventiveTreatmentResponse struct {
	ID                uuid.UUID                      `json:"id"`
	PetID             uuid.UUID                      `json:"pet_id"`
	PetName           string                         `json:"pet_name"`
	OwnerID           uuid.UUID                      `json:"owner_id"`
	OwnerName         string                         `json:"owner_name"`
	ConsultationID    *uuid.UUID                     `json:"consultation_id"`
	VeterinarianID    uuid.UUID                      `json:"veterinarian_id"`
	VeterinarianName  string                         `json:"veterinarian_name"`
	ProductID         *uuid.UUID                     `json:"product_id"`
	ProductName       string                         `json:"product_name"`
	Type              models.PreventiveTreatmentType `json:"type"`
	BiologicalName    string                         `json:"biological_name"`
	Laboratory        *string                        `json:"laboratory"`
	Lot               *string                        `json:"lot"`
	LotExpirationDate *date.Date                     `json:"lot_expiration_date"`
	ApplicationDate   date.Date                      `json:"application_date"`
	NextDoseDate      *date.Date                     `json:"next_dose_date"`
	AdministeredDose  *string                        `json:"administered_dose"`
	Notes             *string                        `json:"notes"`
	CreatedAt         time.Time                      `json:"created_at"`
	UpdatedAt         time.Time                      `json:"updated_at"`
}

func toResponse(r *web.Request, treatment models.PreventiveTreatment) preventiveTreatmentResponse {
	location := services.From(r).Location

	petName := ""
	ownerID := uuid.Nil()
	ownerName := ""
	if treatment.Pet != nil {
		petName = treatment.Pet.Name
		ownerID = treatment.Pet.OwnerID
		if treatment.Pet.Owner != nil {
			ownerName = treatment.Pet.Owner.Name
		}
	}

	veterinarianName := ""
	if treatment.Veterinarian != nil && treatment.Veterinarian.User != nil {
		veterinarianName = treatment.Veterinarian.User.Name
	}

	productName := ""
	if treatment.Product != nil {
		productName = treatment.Product.Name
	}

	return preventiveTreatmentResponse{
		ID:                treatment.ID,
		PetID:             treatment.PetID,
		PetName:           petName,
		OwnerID:           ownerID,
		OwnerName:         ownerName,
		ConsultationID:    treatment.ConsultationID,
		VeterinarianID:    treatment.VeterinarianID,
		VeterinarianName:  veterinarianName,
		ProductID:         treatment.ProductID,
		ProductName:       productName,
		Type:              treatment.Type,
		BiologicalName:    treatment.BiologicalName,
		Laboratory:        treatment.Laboratory,
		Lot:               treatment.Lot,
		LotExpirationDate: treatment.LotExpirationDate,
		ApplicationDate:   treatment.ApplicationDate,
		NextDoseDate:      treatment.NextDoseDate,
		AdministeredDose:  treatment.AdministeredDose,
		Notes:             treatment.Notes,
		CreatedAt:         treatment.CreatedAt.In(location),
		UpdatedAt:         treatment.UpdatedAt.In(location),
	}
}

// Index lista los tratamientos segun el rol
// Admin y veterinarios ven todos y el propietario solo los de sus mascotas
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnyPreventiveTreatment()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	query := model.Query[models.PreventiveTreatment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user", "consultation", "product")

	if user.IsPropietario() {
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

	if filters.PetID != "" {
		petID, err := uuid.Parse(filters.PetID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.MascotaInvalida)
		}
		query = query.WhereEq("pet_id", petID)
	}

	if filters.VeterinarianID != "" {
		veterinarianID, err := uuid.Parse(filters.VeterinarianID)
		if err != nil {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioInvalido)
		}
		query = query.WhereEq("veterinarian_id", veterinarianID)
	}

	if filters.Type != "" {
		switch models.PreventiveTreatmentType(filters.Type) {
		case models.PreventiveTreatmentVacuna, models.PreventiveTreatmentDesparasitacion, models.PreventiveTreatmentOtro:
			query = query.WhereEq("type", filters.Type)
		default:
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.TipoTratamientoInvalido)
		}
	}

	fromDate, fail := parseFilterDate(filters.From, mensajes.FechaDesdeInvalida)
	if fail != nil {
		return fail
	}
	toDate, fail := parseFilterDate(filters.To, mensajes.FechaHastaInvalida)
	if fail != nil {
		return fail
	}
	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return web.Abortf(http.StatusUnprocessableEntity, mensajes.RangoInvertido)
	}
	if fromDate != nil {
		query = query.Where("application_date", ">=", *fromDate)
	}
	if toDate != nil {
		query = query.Where("application_date", "<=", *toDate)
	}

	page, err := query.
		OrderByDesc("application_date").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(treatment models.PreventiveTreatment) preventiveTreatmentResponse {
		return toResponse(r, treatment)
	}))
}

func Show(r *web.Request) *web.Response {
	treatment, err := model.Query[models.PreventiveTreatment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user", "consultation", "product").
		FromRoute(r, "preventiveTreatment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPreventiveTreatment(&treatment)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, treatment)})
}

// Store registra una vacuna o desparasitacion
// La consulta es opcional pero si llega tiene que ser de la misma mascota
// Con product_id se descuenta una dosis del inventario dentro de una transaccion
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreatePreventiveTreatment()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	veterinarian, fail := resolveVeterinarian(r, user, form.VeterinarianID)
	if fail != nil {
		return fail
	}

	if form.ApplicationDate.After(date.TodayIn(r, services.From(r).Location)) {
		return web.Invalid("application_date", mensajes.FechaAplicacionFutura)
	}

	pet, err := model.Find[models.Pet](r, form.PetID)
	if err != nil {
		return web.Fail(err)
	}

	if form.ConsultationID != nil {
		consultation, err := model.Find[models.Consultation](r, *form.ConsultationID)
		if err != nil {
			return web.Fail(err)
		}
		if consultation.PetID != pet.ID {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ConsultaMascotaInvalida)
		}
	}

	input := actions.PreventiveTreatmentInput{
		PetID:             pet.ID,
		ConsultationID:    form.ConsultationID,
		VeterinarianID:    veterinarian.ID,
		Type:              form.Type,
		BiologicalName:    form.BiologicalName,
		Laboratory:        form.Laboratory,
		Lot:               form.Lot,
		ProductID:         form.ProductID,
		ApplicationDate:   form.ApplicationDate,
		LotExpirationDate: form.LotExpirationDate,
		NextDoseDate:      form.NextDoseDate,
		AdministeredDose:  form.AdministeredDose,
		Notes:             form.Notes,
	}

	treatment, err := actions.RegisterPreventiveTreatment(r, input)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrPreventiveVacunaLot):
			return web.Invalid("lot", mensajes.VacunaLoteRequerido)
		case errors.Is(err, actions.ErrPreventiveBiologicalName):
			return web.Invalid("biological_name", mensajes.Requerido)
		case errors.Is(err, actions.ErrPreventiveLotExpiration):
			return web.Invalid("lot_expiration_date", mensajes.LoteVencimientoMenor)
		case errors.Is(err, actions.ErrPreventiveProductInactive):
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.ProductoInactivo)
		}

		var stockErr actions.InsufficientPreventiveStockError
		if errors.As(err, &stockErr) {
			return web.Abortf(http.StatusConflict, "%s %s", mensajes.StockInsuficiente, stockErr.ProductName)
		}

		return web.Fail(err)
	}

	loaded, err := loadTreatment(r, treatment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toResponse(r, loaded)}).WithStatus(http.StatusCreated)
}

// resolveVeterinarian decide con que perfil queda el tratamiento
// El veterinario usa su propio perfil y el admin puede elegir uno o usar el suyo
func resolveVeterinarian(ctx context.Context, user *models.User, sent *uuid.UUID) (*models.Veterinarian, *web.Response) {
	own, err := actions.VeterinarianForUser(ctx, user)
	if err != nil {
		return nil, web.Fail(err)
	}
	if own != nil && !own.IsActive {
		return nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
	}

	if user.IsVeterinario() {
		if own == nil {
			return nil, web.Abortf(http.StatusForbidden, mensajes.VeterinarioNoVinculado)
		}
		if sent != nil && *sent != own.ID {
			return nil, web.Abortf(http.StatusForbidden, mensajes.SoloTratamientoPropio)
		}
		return own, nil
	}

	if !user.IsAdmin() {
		return nil, web.Abort(http.StatusForbidden)
	}

	if sent != nil {
		veterinarian, err := model.Query[models.Veterinarian]().
			With("user").
			WhereEq("id", *sent).
			First(ctx)
		if err != nil {
			return nil, web.Fail(err)
		}
		if !veterinarian.IsActive || (veterinarian.User != nil && !veterinarian.User.IsActive) {
			return nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioNoActivo)
		}
		return &veterinarian, nil
	}

	if own != nil {
		return own, nil
	}

	return nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.VeterinarioRequerido)
}

func parseFilterDate(value, message string) (*date.Date, *web.Response) {
	if value == "" {
		return nil, nil
	}

	parsed, err := date.Parse(value)
	if err != nil {
		return nil, web.Abortf(http.StatusUnprocessableEntity, "%s", message)
	}

	return &parsed, nil
}

func loadTreatment(ctx context.Context, id uuid.UUID) (models.PreventiveTreatment, error) {
	return model.Query[models.PreventiveTreatment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user", "consultation", "product").
		WhereEq("id", id).
		First(ctx)
}
