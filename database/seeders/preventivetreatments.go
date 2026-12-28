package seeders

import (
	"context"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type seedPreventiveTreatment struct {
	PetName          string
	VetEmail         string
	ConsultationAt   *time.Time
	Type             models.PreventiveTreatmentType
	BiologicalName   string
	Laboratory       string
	Lot              string
	ApplicationDate  date.Date
	NextDoseDate     date.Date
	HasNextDose      bool
	AdministeredDose string
	Notes            string
}

// PreventiveTreatments deja vacunas y desparasitaciones de LUNA y MICHI
// Se puede correr varias veces porque busca por mascota biologico y fecha
func preventiveTreatments(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "pets"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "veterinarians"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "consultations"); err != nil {
		return err
	}

	owner, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", "1020304050").
		First(ctx)
	if err != nil {
		return err
	}

	luna, err := model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", "LUNA").
		First(ctx)
	if err != nil {
		return err
	}
	michi, err := model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", "MICHI").
		First(ctx)
	if err != nil {
		return err
	}

	user, err := model.Query[models.User]().
		WhereEq("email", "veterinario@greta.com").
		First(ctx)
	if err != nil {
		return err
	}
	veterinarian, err := model.Query[models.Veterinarian]().
		WhereEq("user_id", user.ID).
		First(ctx)
	if err != nil {
		return err
	}

	pets := map[string]models.Pet{
		"LUNA":  luna,
		"MICHI": michi,
	}

	seed := []seedPreventiveTreatment{
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2026, 1, 15, 13, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA ANTIRRABICA",
			Laboratory:       "MSD",
			Lot:              "RAB-2026-01",
			ApplicationDate:  date.Date{Year: 2026, Month: 1, Day: 15},
			NextDoseDate:     date.Date{Year: 2027, Month: 1, Day: 15},
			HasNextDose:      true,
			AdministeredDose: "1 ML",
			Notes:            "SIN REACCIONES",
		},
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2026, 3, 10, 14, 0),
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   "FEBENDAZOL",
			Laboratory:       "ZOETIS",
			Lot:              "DESP-2026-03",
			ApplicationDate:  date.Date{Year: 2026, Month: 3, Day: 10},
			NextDoseDate:     date.Date{Year: 2026, Month: 12, Day: 10},
			HasNextDose:      true,
			AdministeredDose: "1 TABLETA",
			Notes:            "REPETIR CADA NUEVE MESES",
		},
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2026, 11, 5, 14, 30),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA POLIVALENTE",
			Laboratory:       "BOEHRINGER",
			Lot:              "POL-2026-11",
			ApplicationDate:  date.Date{Year: 2026, Month: 11, Day: 5},
			NextDoseDate:     date.Date{Year: 2027, Month: 11, Day: 5},
			HasNextDose:      true,
			AdministeredDose: "1 ML",
		},
		{
			PetName:          "LUNA",
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA BORDETELLA",
			Laboratory:       "MSD",
			Lot:              "BOR-2026-09",
			ApplicationDate:  date.Date{Year: 2026, Month: 9, Day: 1},
			AdministeredDose: "1 ML",
			Notes:            "SIN PROXIMA DOSIS PROGRAMADA",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2026, 2, 3, 15, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA TRIPLE FELINA",
			Laboratory:       "BOEHRINGER",
			Lot:              "TRI-2026-02",
			ApplicationDate:  date.Date{Year: 2026, Month: 2, Day: 3},
			NextDoseDate:     date.Date{Year: 2027, Month: 2, Day: 3},
			HasNextDose:      true,
			AdministeredDose: "1 ML",
			Notes:            "SIN REACCIONES",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2026, 9, 9, 15, 30),
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   "PRAZICANTEL",
			Laboratory:       "BAYER",
			Lot:              "DESP-2026-09",
			ApplicationDate:  date.Date{Year: 2026, Month: 9, Day: 9},
			NextDoseDate:     date.Date{Year: 2026, Month: 12, Day: 9},
			HasNextDose:      true,
			AdministeredDose: "1/2 TABLETA",
			Notes:            "REPETIR CADA TRES MESES",
		},
		{
			PetName:          "MICHI",
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA ANTIRRABICA",
			Laboratory:       "MSD",
			Lot:              "RAB-2026-06",
			ApplicationDate:  date.Date{Year: 2026, Month: 6, Day: 15},
			NextDoseDate:     date.Date{Year: 2027, Month: 6, Day: 15},
			HasNextDose:      true,
			AdministeredDose: "1 ML",
		},
		{
			PetName:          "MICHI",
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   "FIPRONIL",
			Laboratory:       "MERIAL",
			Lot:              "EXT-2026-10",
			ApplicationDate:  date.Date{Year: 2026, Month: 10, Day: 1},
			NextDoseDate:     date.Date{Year: 2026, Month: 11, Day: 1},
			HasNextDose:      true,
			AdministeredDose: "1 PIPETA",
			Notes:            "APLICAR CADA MES",
		},
	}

	if err := createSeedPreventiveTreatments(ctx, seed, pets, veterinarian); err != nil {
		return err
	}
	return seedExtraPreventiveTreatments(ctx)
}

func createSeedPreventiveTreatments(
	ctx context.Context,
	seed []seedPreventiveTreatment,
	pets map[string]models.Pet,
	veterinarian models.Veterinarian,
	vetsByEmail ...map[string]uuid.UUID,
) error {
	for _, item := range seed {
		pet := pets[item.PetName]
		vetID := veterinarian.ID
		if item.VetEmail != "" && len(vetsByEmail) > 0 {
			if id, ok := vetsByEmail[0][item.VetEmail]; ok {
				vetID = id
			}
		}

		var consultationID *uuid.UUID
		if item.ConsultationAt != nil {
			consultation, err := model.Query[models.Consultation]().
				WhereEq("pet_id", pet.ID).
				WhereEq("consulted_at", *item.ConsultationAt).
				First(ctx)
			if err != nil {
				return err
			}
			consultationID = &consultation.ID
		}

		var nextDose *date.Date
		if item.HasNextDose {
			value := item.NextDoseDate
			nextDose = &value
		}

		laboratory := item.Laboratory
		lot := item.Lot
		dose := item.AdministeredDose
		notes := item.Notes
		var notesPtr *string
		if notes != "" {
			notesPtr = &notes
		}

		_, _, err := model.FirstOrCreate[models.PreventiveTreatment](ctx, db.Values{
			"pet_id":           pet.ID,
			"biological_name":  item.BiologicalName,
			"application_date": item.ApplicationDate,
		}, db.Values{
			"consultation_id":   consultationID,
			"veterinarian_id":   vetID,
			"type":              item.Type,
			"biological_name":   item.BiologicalName,
			"laboratory":        laboratory,
			"lot":               lot,
			"application_date":  item.ApplicationDate,
			"next_dose_date":    nextDose,
			"administered_dose": dose,
			"notes":             notesPtr,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func preventiveConsultationTime(year int, month time.Month, day, hour, minute int) *time.Time {
	value := time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
	return &value
}
