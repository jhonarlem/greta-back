package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// El seeder deja las vacunas y desparasitaciones de LUNA y MICHI sin duplicar
func TestPreventiveTreatmentsSeederCreatesTheHistory(t *testing.T) {
	client := tests.New(t)

	client.Seed("preventive_treatments").Seed("preventive_treatments")

	client.AssertDatabaseCount("preventive_treatments", 92)
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "VACUNA ANTIRRABICA",
		"type":             "vacuna",
		"laboratory":       "MSD",
		"lot":              "RAB-2026-01",
		"application_date": "2026-01-15",
		"next_dose_date":   "2027-01-15",
	})
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "FEBENDAZOL",
		"type":             "desparasitacion",
		"application_date": "2026-03-10",
		"next_dose_date":   "2026-12-10",
	})
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "VACUNA BORDETELLA",
		"application_date": "2026-09-01",
		"next_dose_date":   nil,
	})
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "PRAZICANTEL",
		"application_date": "2026-09-09",
		"next_dose_date":   "2026-12-09",
	})
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "FIPRONIL",
		"type":             "desparasitacion",
		"application_date": "2026-10-01",
		"next_dose_date":   "2026-11-01",
	})

	consultation, err := model.Query[models.Consultation]().
		WhereEq("consulted_at", time.Date(2026, 1, 15, 13, 0, 0, 0, time.UTC)).
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la consulta del seeder: %v", err)
	}

	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name": "VACUNA ANTIRRABICA",
		"consultation_id": consultation.ID,
	})
}
