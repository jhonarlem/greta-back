package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

// El seeder de historia deja la etapa inicial completa de LUNA y MICHI sin duplicar
func TestMedicalHistorySeederCreatesTheFullHistory(t *testing.T) {
	client := tests.New(t)

	client.Seed("medical_history").Seed("medical_history")

	client.AssertDatabaseCount("consultations", 85)
	client.AssertDatabaseCount("consultation_products", 70)
	client.AssertDatabaseCount("preventive_treatments", 102)

	client.AssertDatabaseHas("consultations", db.Values{
		"reason":       "PRIMERA VISITA",
		"diagnosis":    "CACHORRO SANO",
		"consulted_at": time.Date(2025, 4, 10, 13, 0, 0, 0, time.UTC),
	})
	client.AssertDatabaseHas("consultations", db.Values{
		"reason":    "OJOS ROJOS",
		"diagnosis": "CONJUNTIVITIS",
	})
	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "VACUNA TRIPLE FELINA",
		"application_date": "2025-05-12",
		"type":             "vacuna",
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "VACUNA POLIVALENTE CANINA",
		"current_stock": numeric.FromInt(4),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "VACUNA ANTIRRABICA",
		"current_stock": numeric.FromInt(7),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "DESPARASITANTE CANINO",
		"current_stock": numeric.FromInt(18),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "SHAMPOO ANTIPULGAS",
		"current_stock": numeric.FromInt(8),
	})
	client.AssertDatabaseHas("pets", db.Values{
		"name":              "LUNA",
		"current_weight_kg": numeric.MustParse("12.50"),
	})

	consultation, err := model.Query[models.Consultation]().
		WhereEq("consulted_at", time.Date(2025, 5, 12, 15, 0, 0, 0, time.UTC)).
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la consulta de la primera visita: %v", err)
	}

	client.AssertDatabaseHas("preventive_treatments", db.Values{
		"biological_name":  "VACUNA TRIPLE FELINA",
		"application_date": "2025-05-12",
		"consultation_id":  consultation.ID,
	})
}
