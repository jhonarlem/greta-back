package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func preventiveTreatmentPayload(petID string) map[string]any {
	return map[string]any{
		"pet_id":            petID,
		"type":              "vacuna",
		"biological_name":   "vacuna antirrabica",
		"laboratory":        "msd",
		"lot":               "rab-2026-01",
		"application_date":  "2026-12-01",
		"next_dose_date":    "2027-12-01",
		"administered_dose": "1 ml",
		"notes":             "sin reacciones",
	}
}

// createPreventiveTreatment arma un tratamiento con fechas fijas para el carne y las alertas
func createPreventiveTreatment(
	t *testing.T,
	client *laraveltest.Client,
	pet models.Pet,
	veterinarian models.Veterinarian,
	applicationDate, nextDoseDate string,
) models.PreventiveTreatment {
	t.Helper()

	application, err := date.Parse(applicationDate)
	if err != nil {
		t.Fatalf("fecha de aplicación inválida: %v", err)
	}

	var nextDose *date.Date
	if nextDoseDate != "" {
		parsed, err := date.Parse(nextDoseDate)
		if err != nil {
			t.Fatalf("fecha de próxima dosis inválida: %v", err)
		}
		nextDose = &parsed
	}

	return client.Create(
		factories.PreventiveTreatment.For("pet", pet).For("veterinarian", veterinarian),
		func(treatment *models.PreventiveTreatment) {
			treatment.ApplicationDate = application
			treatment.NextDoseDate = nextDose
		},
	)
}
