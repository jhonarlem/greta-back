package preventivealerts

import (
	"net/http"
	"strconv"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
	"app/support/preventivos"
)

type IndexRequest struct {
	Days string `json:"days"`
}

type alertResponse struct {
	ID                uuid.UUID                      `json:"id"`
	PetID             uuid.UUID                      `json:"pet_id"`
	PetName           string                         `json:"pet_name"`
	OwnerID           uuid.UUID                      `json:"owner_id"`
	OwnerName         string                         `json:"owner_name"`
	VeterinarianID    uuid.UUID                      `json:"veterinarian_id"`
	VeterinarianName  string                         `json:"veterinarian_name"`
	Type              models.PreventiveTreatmentType `json:"type"`
	BiologicalName    string                         `json:"biological_name"`
	Laboratory        *string                        `json:"laboratory"`
	Lot               *string                        `json:"lot"`
	ApplicationDate   date.Date                      `json:"application_date"`
	NextDoseDate      *date.Date                     `json:"next_dose_date"`
	Status            preventivos.Status             `json:"status"`
	DaysUntilNextDose *int                           `json:"days_until_next_dose"`
}

// Index lista las proximas dosis de los tratamientos preventivos
// Incluye las vencidas y las que caen dentro de la ventana de dias
func Index(r *web.Request) *web.Response {
	filters := IndexRequest{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewAnyPreventiveTreatment()); err != nil {
		return web.Fail(err)
	}

	days := services.From(r).DoseThresholdDays
	if filters.Days != "" {
		parsed, err := strconv.Atoi(filters.Days)
		if err != nil || parsed < 1 || parsed > 365 {
			return web.Abortf(http.StatusUnprocessableEntity, mensajes.DiasInvalidos)
		}
		days = parsed
	}

	user := models.CurrentUser(r)
	query := model.Query[models.PreventiveTreatment]().
		With("pet", "pet.owner", "veterinarian", "veterinarian.user").
		WhereNotNull("next_dose_date")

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

	today := date.TodayIn(r, services.From(r).Location)
	query = query.Where("next_dose_date", "<=", today.AddDays(days))

	page, err := query.
		OrderBy("next_dose_date").
		OrderBy("id").
		Paginate(r, r.Page(services.From(r).PageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page.Map(func(treatment models.PreventiveTreatment) alertResponse {
		return toResponse(today, days, treatment)
	}))
}

func toResponse(today date.Date, days int, treatment models.PreventiveTreatment) alertResponse {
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

	return alertResponse{
		ID:                treatment.ID,
		PetID:             treatment.PetID,
		PetName:           petName,
		OwnerID:           ownerID,
		OwnerName:         ownerName,
		VeterinarianID:    treatment.VeterinarianID,
		VeterinarianName:  veterinarianName,
		Type:              treatment.Type,
		BiologicalName:    treatment.BiologicalName,
		Laboratory:        treatment.Laboratory,
		Lot:               treatment.Lot,
		ApplicationDate:   treatment.ApplicationDate,
		NextDoseDate:      treatment.NextDoseDate,
		Status:            preventivos.StatusFor(treatment.NextDoseDate, today, days),
		DaysUntilNextDose: preventivos.DaysUntil(today, treatment.NextDoseDate),
	}
}
