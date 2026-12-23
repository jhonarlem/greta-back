package pethistories

import (
	"net/http"
	"sort"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/support/mensajes"
	"app/support/preventivos"
)

type HistoryFilters struct {
	Type string `json:"type"`
	From string `json:"from"`
	To   string `json:"to"`
}

type petResponse struct {
	ID              uuid.UUID        `json:"id"`
	Name            string           `json:"name"`
	Species         models.Species   `json:"species"`
	Breed           *string          `json:"breed"`
	Sex             models.Sex       `json:"sex"`
	BirthDateApprox *date.Date       `json:"birth_date_approx"`
	CurrentWeightKg *numeric.Decimal `json:"current_weight_kg"`
	Status          models.PetStatus `json:"status"`
	OwnerID         uuid.UUID        `json:"owner_id"`
	OwnerName       string           `json:"owner_name"`
}

type summaryResponse struct {
	Consultations        int                 `json:"consultations"`
	PreventiveTreatments int                 `json:"preventive_treatments"`
	LastConsultationAt   *time.Time          `json:"last_consultation_at"`
	LastTreatmentDate    *date.Date          `json:"last_treatment_date"`
	NextDoseDate         *date.Date          `json:"next_dose_date"`
	NextDoseStatus       *preventivos.Status `json:"next_dose_status"`
}

type eventResponse struct {
	Type             string              `json:"type"`
	ID               uuid.UUID           `json:"id"`
	Date             string              `json:"date"`
	Title            string              `json:"title"`
	Diagnosis        *string             `json:"diagnosis"`
	Treatment        *string             `json:"treatment"`
	NextDoseDate     *date.Date          `json:"next_dose_date"`
	Status           *preventivos.Status `json:"status"`
	VeterinarianName string              `json:"veterinarian_name"`
	WeightKg         *numeric.Decimal    `json:"weight_kg"`
	TemperatureC     *numeric.Decimal    `json:"temperature_c"`
}

type historyEvent struct {
	Response eventResponse
	SortAt   time.Time
}

type historyResponse struct {
	Pet         petResponse     `json:"pet"`
	Summary     summaryResponse `json:"summary"`
	Events      []eventResponse `json:"events"`
	CurrentPage int             `json:"current_page"`
	LastPage    int             `json:"last_page"`
	PerPage     int             `json:"per_page"`
	Total       int             `json:"total"`
}

// Show arma la historia clinica de una mascota con consultas y preventivos
// El resumen y los eventos respetan los filtros de tipo y fecha
func Show(r *web.Request) *web.Response {
	filters := HistoryFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	pet, err := model.Query[models.Pet]().
		With("owner").
		FromRoute(r, "pet")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPet(&pet)); err != nil {
		return web.Fail(err)
	}

	fromDate, toDate, fail := parseRange(filters)
	if fail != nil {
		return fail
	}

	includeConsultations, includeTreatments, fail := historyScope(filters.Type)
	if fail != nil {
		return fail
	}

	location := services.From(r).Location
	today := date.TodayIn(r, location)
	threshold := services.From(r).DoseThresholdDays

	var consultations []models.Consultation
	if includeConsultations {
		query := model.Query[models.Consultation]().
			With("veterinarian", "veterinarian.user").
			WhereEq("pet_id", pet.ID)
		if fromDate != nil {
			query = query.Where("consulted_at", ">=", fromDate.In(location).UTC())
		}
		if toDate != nil {
			query = query.Where("consulted_at", "<", toDate.AddDays(1).In(location).UTC())
		}

		consultations, err = query.
			OrderByDesc("consulted_at").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	var treatments []models.PreventiveTreatment
	if includeTreatments {
		query := model.Query[models.PreventiveTreatment]().
			With("veterinarian", "veterinarian.user").
			WhereEq("pet_id", pet.ID)
		if fromDate != nil {
			query = query.Where("application_date", ">=", *fromDate)
		}
		if toDate != nil {
			query = query.Where("application_date", "<=", *toDate)
		}

		treatments, err = query.
			OrderByDesc("application_date").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	events := make([]historyEvent, 0, len(consultations)+len(treatments))

	for _, consultation := range consultations {
		veterinarianName := ""
		if consultation.Veterinarian != nil && consultation.Veterinarian.User != nil {
			veterinarianName = consultation.Veterinarian.User.Name
		}

		diagnosis := consultation.Diagnosis
		events = append(events, historyEvent{
			SortAt: consultation.ConsultedAt.In(location),
			Response: eventResponse{
				Type:             "consulta",
				ID:               consultation.ID,
				Date:             consultation.ConsultedAt.In(location).Format(time.RFC3339),
				Title:            consultation.Reason,
				Diagnosis:        &diagnosis,
				Treatment:        consultation.Treatment,
				VeterinarianName: veterinarianName,
				WeightKg:         consultation.WeightKg,
				TemperatureC:     consultation.TemperatureC,
			},
		})
	}

	for _, treatment := range treatments {
		veterinarianName := ""
		if treatment.Veterinarian != nil && treatment.Veterinarian.User != nil {
			veterinarianName = treatment.Veterinarian.User.Name
		}

		status := preventivos.StatusFor(treatment.NextDoseDate, today, threshold)
		events = append(events, historyEvent{
			SortAt: treatment.ApplicationDate.In(location),
			Response: eventResponse{
				Type:             "preventivo",
				ID:               treatment.ID,
				Date:             treatment.ApplicationDate.String(),
				Title:            treatment.BiologicalName,
				NextDoseDate:     treatment.NextDoseDate,
				Status:           &status,
				VeterinarianName: veterinarianName,
			},
		})
	}

	sort.SliceStable(events, func(i, j int) bool {
		return events[i].SortAt.After(events[j].SortAt)
	})

	responses := make([]eventResponse, 0, len(events))
	for _, event := range events {
		responses = append(responses, event.Response)
	}

	page := r.Page(services.From(r).PageSize)
	perPage := max(page.Size, 1)
	total := len(responses)
	lastPage := max((total+perPage-1)/perPage, 1)
	currentPage := min(max(page.Number, 1), lastPage)
	start := (currentPage - 1) * perPage
	end := min(start+perPage, total)
	paged := make([]eventResponse, end-start)
	copy(paged, responses[start:end])

	ownerName := ""
	if pet.Owner != nil {
		ownerName = pet.Owner.Name
	}

	return web.JSON(map[string]any{"data": historyResponse{
		Pet: petResponse{
			ID:              pet.ID,
			Name:            pet.Name,
			Species:         pet.Species,
			Breed:           pet.Breed,
			Sex:             pet.Sex,
			BirthDateApprox: pet.BirthDateApprox,
			CurrentWeightKg: pet.CurrentWeightKg,
			Status:          pet.Status,
			OwnerID:         pet.OwnerID,
			OwnerName:       ownerName,
		},
		Summary:     summary(consultations, treatments, location, today, threshold),
		Events:      paged,
		CurrentPage: currentPage,
		LastPage:    lastPage,
		PerPage:     perPage,
		Total:       total,
	}})
}

func summary(
	consultations []models.Consultation,
	treatments []models.PreventiveTreatment,
	location *time.Location,
	today date.Date,
	threshold int,
) summaryResponse {
	result := summaryResponse{
		Consultations:        len(consultations),
		PreventiveTreatments: len(treatments),
	}

	if len(consultations) > 0 {
		last := consultations[0].ConsultedAt.In(location)
		result.LastConsultationAt = &last
	}

	if len(treatments) > 0 {
		last := treatments[0].ApplicationDate
		result.LastTreatmentDate = &last
	}

	var nextDose *date.Date
	for _, treatment := range treatments {
		if treatment.NextDoseDate == nil {
			continue
		}
		if nextDose == nil || treatment.NextDoseDate.Before(*nextDose) {
			value := *treatment.NextDoseDate
			nextDose = &value
		}
	}

	if nextDose != nil {
		status := preventivos.StatusFor(nextDose, today, threshold)
		result.NextDoseDate = nextDose
		result.NextDoseStatus = &status
	}

	return result
}

func parseRange(filters HistoryFilters) (*date.Date, *date.Date, *web.Response) {
	var fromDate, toDate *date.Date

	if filters.From != "" {
		parsed, err := date.Parse(filters.From)
		if err != nil {
			return nil, nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaDesdeInvalida)
		}
		fromDate = &parsed
	}

	if filters.To != "" {
		parsed, err := date.Parse(filters.To)
		if err != nil {
			return nil, nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.FechaHastaInvalida)
		}
		toDate = &parsed
	}

	if fromDate != nil && toDate != nil && fromDate.After(*toDate) {
		return nil, nil, web.Abortf(http.StatusUnprocessableEntity, mensajes.RangoInvertido)
	}

	return fromDate, toDate, nil
}

func historyScope(kind string) (bool, bool, *web.Response) {
	switch kind {
	case "":
		return true, true, nil
	case "consulta":
		return true, false, nil
	case "preventivo":
		return false, true, nil
	default:
		return false, false, web.Abortf(http.StatusUnprocessableEntity, mensajes.TipoHistoriaInvalido)
	}
}
