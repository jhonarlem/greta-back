package petcards

import (
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/support/preventivos"
)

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

type treatmentResponse struct {
	ID                uuid.UUID                      `json:"id"`
	ConsultationID    *uuid.UUID                     `json:"consultation_id"`
	VeterinarianID    uuid.UUID                      `json:"veterinarian_id"`
	VeterinarianName  string                         `json:"veterinarian_name"`
	Type              models.PreventiveTreatmentType `json:"type"`
	BiologicalName    string                         `json:"biological_name"`
	Laboratory        *string                        `json:"laboratory"`
	Lot               *string                        `json:"lot"`
	ApplicationDate   date.Date                      `json:"application_date"`
	NextDoseDate      *date.Date                     `json:"next_dose_date"`
	AdministeredDose  *string                        `json:"administered_dose"`
	Notes             *string                        `json:"notes"`
	Status            preventivos.Status             `json:"status"`
	DaysUntilNextDose *int                           `json:"days_until_next_dose"`
}

type cardResponse struct {
	Pet        petResponse         `json:"pet"`
	Treatments []treatmentResponse `json:"treatments"`
}

// Show devuelve el carne digital de una mascota con el estado de cada proxima dosis
func Show(r *web.Request) *web.Response {
	pet, err := model.Query[models.Pet]().
		With("owner").
		FromRoute(r, "pet")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPet(&pet)); err != nil {
		return web.Fail(err)
	}

	treatments, err := model.Query[models.PreventiveTreatment]().
		With("veterinarian", "veterinarian.user").
		WhereEq("pet_id", pet.ID).
		OrderByDesc("application_date").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	today := date.TodayIn(r, services.From(r).Location)
	threshold := services.From(r).DoseThresholdDays

	items := make([]treatmentResponse, 0, len(treatments))
	for _, treatment := range treatments {
		veterinarianName := ""
		if treatment.Veterinarian != nil && treatment.Veterinarian.User != nil {
			veterinarianName = treatment.Veterinarian.User.Name
		}

		items = append(items, treatmentResponse{
			ID:                treatment.ID,
			ConsultationID:    treatment.ConsultationID,
			VeterinarianID:    treatment.VeterinarianID,
			VeterinarianName:  veterinarianName,
			Type:              treatment.Type,
			BiologicalName:    treatment.BiologicalName,
			Laboratory:        treatment.Laboratory,
			Lot:               treatment.Lot,
			ApplicationDate:   treatment.ApplicationDate,
			NextDoseDate:      treatment.NextDoseDate,
			AdministeredDose:  treatment.AdministeredDose,
			Notes:             treatment.Notes,
			Status:            preventivos.StatusFor(treatment.NextDoseDate, today, threshold),
			DaysUntilNextDose: preventivos.DaysUntil(today, treatment.NextDoseDate),
		})
	}

	ownerName := ""
	if pet.Owner != nil {
		ownerName = pet.Owner.Name
	}

	return web.JSON(map[string]any{"data": cardResponse{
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
		Treatments: items,
	}})
}
