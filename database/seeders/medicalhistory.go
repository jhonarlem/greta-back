package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// MedicalHistory deja una historia clinica completa de LUNA y MICHI
// Llama a los seeders base y agrega la etapa inicial de vacunacion y controles
// Se puede correr varias veces porque cada registro busca por mascota y fecha
func medicalHistory(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "consultations"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "preventive_treatments"); err != nil {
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

	skus := []string{
		skuVacunaPolivalente,
		skuDesparasitanteCanino,
		skuVacunaAntirrabica,
		skuShampooAntipulgas,
	}
	rows, err := model.Query[models.Product]().WhereIn("sku", skus).Get(ctx)
	if err != nil {
		return err
	}
	bySKU := make(map[string]models.Product, len(rows))
	for _, product := range rows {
		bySKU[product.SKU] = product
	}

	consultations := []seedConsultation{
		{
			PetID:           luna.ID,
			ConsultedAt:     medicalHistoryTime(2025, 4, 10, 13, 0),
			WeightKg:        "2.10",
			TemperatureC:    "38.50",
			HeartRate:       120,
			RespiratoryRate: 30,
			Reason:          "PRIMERA VISITA",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "CACHORRO SANO",
			Treatment:       "INICIA ESQUEMA DE VACUNACION",
			Observations:    "PRIMERA DOSIS DEL ESQUEMA",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaPolivalente, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
				{SKU: skuDesparasitanteCanino, Quantity: numeric.MustParse("1.00"), Route: "ORAL"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     medicalHistoryTime(2025, 4, 25, 13, 0),
			WeightKg:        "3.40",
			TemperatureC:    "38.40",
			HeartRate:       118,
			RespiratoryRate: 28,
			Reason:          "SEGUNDA DOSIS",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "SEGUNDA DOSIS POLIVALENTE",
			Observations:    "SIN REACCIONES",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaPolivalente, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     medicalHistoryTime(2025, 5, 10, 13, 0),
			WeightKg:        "4.80",
			TemperatureC:    "38.60",
			HeartRate:       116,
			RespiratoryRate: 26,
			Reason:          "TERCERA DOSIS",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "TERCERA DOSIS POLIVALENTE",
			Observations:    "ESQUEMA INICIAL COMPLETO",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaPolivalente, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     medicalHistoryTime(2025, 11, 20, 14, 0),
			WeightKg:        "8.90",
			TemperatureC:    "38.30",
			HeartRate:       100,
			RespiratoryRate: 22,
			Reason:          "REFUERZO ANTIRRABICO",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "VACUNA ANTIRRABICA",
			Observations:    "SIN REACCIONES",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaAntirrabica, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     medicalHistoryTime(2026, 2, 20, 14, 0),
			WeightKg:        "11.30",
			TemperatureC:    "38.40",
			HeartRate:       96,
			RespiratoryRate: 22,
			Reason:          "CONTROL GENERAL",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "NINGUNO",
			Observations:    "PESO ADECUADO",
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     medicalHistoryTime(2026, 7, 1, 15, 0),
			WeightKg:        "12.10",
			TemperatureC:    "38.50",
			HeartRate:       94,
			RespiratoryRate: 21,
			Reason:          "ALERGIA EN LA PIEL",
			Symptoms:        "PICOR EN EL LOMO",
			Diagnosis:       "DERMATITIS ALERGICA",
			Treatment:       "SHAMPOO MEDICADO",
			Observations:    "REVISAR ALIMENTACION",
			Products: []seedConsultationProduct{
				{SKU: skuShampooAntipulgas, Quantity: numeric.MustParse("1.00"), Route: "TOPICA"},
			},
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2025, 5, 12, 15, 0),
			WeightKg:        "1.20",
			TemperatureC:    "38.60",
			HeartRate:       160,
			RespiratoryRate: 32,
			Reason:          "PRIMERA VISITA",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "GATITO SANO",
			Treatment:       "INICIA ESQUEMA",
			Observations:    "PRIMERA DOSIS DEL ESQUEMA",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaAntirrabica, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
			},
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2025, 5, 26, 15, 0),
			WeightKg:        "1.60",
			TemperatureC:    "38.50",
			HeartRate:       156,
			RespiratoryRate: 30,
			Reason:          "SEGUNDA DOSIS",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "SEGUNDA DOSIS TRIPLE FELINA",
			Observations:    "SIN REACCIONES",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2025, 6, 9, 15, 0),
			WeightKg:        "2.00",
			TemperatureC:    "38.40",
			HeartRate:       152,
			RespiratoryRate: 30,
			Reason:          "TERCERA DOSIS",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "TERCERA DOSIS TRIPLE FELINA",
			Observations:    "ESQUEMA INICIAL COMPLETO",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2025, 11, 15, 16, 0),
			WeightKg:        "3.20",
			TemperatureC:    "38.50",
			HeartRate:       148,
			RespiratoryRate: 28,
			Reason:          "REFUERZO ANTIRRABICO",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "VACUNA ANTIRRABICA",
			Observations:    "SIN REACCIONES",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2026, 1, 10, 16, 0),
			WeightKg:        "3.70",
			TemperatureC:    "38.40",
			HeartRate:       146,
			RespiratoryRate: 26,
			Reason:          "CONTROL DE PESO",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PESO ADECUADO",
			Treatment:       "NINGUNO",
			Observations:    "MANTENER DIETA",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2026, 8, 5, 16, 0),
			WeightKg:        "4.10",
			TemperatureC:    "38.60",
			HeartRate:       150,
			RespiratoryRate: 28,
			Reason:          "OJOS ROJOS",
			Symptoms:        "SECRECION OCULAR",
			Diagnosis:       "CONJUNTIVITIS",
			Treatment:       "LIMPIEZA CON SUERO",
			Observations:    "REVISAR EN CINCO DIAS",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     medicalHistoryTime(2026, 12, 1, 16, 0),
			WeightKg:        "4.20",
			TemperatureC:    "38.50",
			HeartRate:       144,
			RespiratoryRate: 26,
			Reason:          "CONTROL GENERAL",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "NINGUNO",
			Observations:    "TODO BIEN",
		},
	}

	if err := createSeedConsultations(ctx, consultations, veterinarian.ID, bySKU); err != nil {
		return err
	}

	treatments := []seedPreventiveTreatment{
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2025, 4, 10, 13, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA POLIVALENTE",
			Laboratory:       "BOEHRINGER",
			Lot:              "POL-2025-04",
			ApplicationDate:  date.Date{Year: 2025, Month: 4, Day: 10},
			AdministeredDose: "1 ML",
			Notes:            "PRIMERA DOSIS DEL ESQUEMA",
		},
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2025, 4, 25, 13, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA POLIVALENTE",
			Laboratory:       "BOEHRINGER",
			Lot:              "POL-2025-04B",
			ApplicationDate:  date.Date{Year: 2025, Month: 4, Day: 25},
			AdministeredDose: "1 ML",
			Notes:            "SEGUNDA DOSIS DEL ESQUEMA",
		},
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2025, 5, 10, 13, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA POLIVALENTE",
			Laboratory:       "BOEHRINGER",
			Lot:              "POL-2025-05",
			ApplicationDate:  date.Date{Year: 2025, Month: 5, Day: 10},
			AdministeredDose: "1 ML",
			Notes:            "TERCERA DOSIS DEL ESQUEMA",
		},
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2025, 4, 10, 13, 0),
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   "DESPARASITANTE",
			Laboratory:       "ZOETIS",
			Lot:              "DESP-2025-04",
			ApplicationDate:  date.Date{Year: 2025, Month: 4, Day: 10},
			AdministeredDose: "1 TABLETA",
			Notes:            "PRIMERA DESPARASITACION",
		},
		{
			PetName:          "LUNA",
			ConsultationAt:   preventiveConsultationTime(2025, 11, 20, 14, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA ANTIRRABICA",
			Laboratory:       "MSD",
			Lot:              "RAB-2025-11",
			ApplicationDate:  date.Date{Year: 2025, Month: 11, Day: 20},
			AdministeredDose: "1 ML",
			Notes:            "PRIMER REFUERZO",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2025, 5, 12, 15, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA TRIPLE FELINA",
			Laboratory:       "BOEHRINGER",
			Lot:              "TRI-2025-05",
			ApplicationDate:  date.Date{Year: 2025, Month: 5, Day: 12},
			AdministeredDose: "1 ML",
			Notes:            "PRIMERA DOSIS DEL ESQUEMA",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2025, 5, 26, 15, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA TRIPLE FELINA",
			Laboratory:       "BOEHRINGER",
			Lot:              "TRI-2025-05B",
			ApplicationDate:  date.Date{Year: 2025, Month: 5, Day: 26},
			AdministeredDose: "1 ML",
			Notes:            "SEGUNDA DOSIS DEL ESQUEMA",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2025, 6, 9, 15, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA TRIPLE FELINA",
			Laboratory:       "BOEHRINGER",
			Lot:              "TRI-2025-06",
			ApplicationDate:  date.Date{Year: 2025, Month: 6, Day: 9},
			AdministeredDose: "1 ML",
			Notes:            "TERCERA DOSIS DEL ESQUEMA",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2025, 5, 12, 15, 0),
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   "DESPARASITANTE",
			Laboratory:       "ZOETIS",
			Lot:              "DESP-2025-05",
			ApplicationDate:  date.Date{Year: 2025, Month: 5, Day: 12},
			AdministeredDose: "1/2 TABLETA",
			Notes:            "PRIMERA DESPARASITACION",
		},
		{
			PetName:          "MICHI",
			ConsultationAt:   preventiveConsultationTime(2025, 11, 15, 16, 0),
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   "VACUNA ANTIRRABICA",
			Laboratory:       "MSD",
			Lot:              "RAB-2025-11",
			ApplicationDate:  date.Date{Year: 2025, Month: 11, Day: 15},
			AdministeredDose: "1 ML",
			Notes:            "PRIMER REFUERZO",
		},
	}

	return createSeedPreventiveTreatments(ctx, treatments, pets, veterinarian)
}

func medicalHistoryTime(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}
