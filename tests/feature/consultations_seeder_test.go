package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/tests"
)

// El seeder deja consultas realistas de varias mascotas sin duplicar
func TestConsultationsSeederCreatesTheHistory(t *testing.T) {
	client := tests.New(t)

	client.Seed("consultations").Seed("consultations")

	client.AssertDatabaseCount("consultations", 72)
	client.AssertDatabaseCount("consultation_products", 64)
	client.AssertDatabaseHas("consultations", db.Values{
		"reason":    "CONTROL ANUAL",
		"diagnosis": "PACIENTE SANO",
	})
	client.AssertDatabaseHas("consultations", db.Values{
		"reason":    "RASCADO DE OIDO",
		"diagnosis": "OTITIS EXTERNA",
	})
	client.AssertDatabaseHas("consultation_products", db.Values{
		"administration_route": "SUBCUTANEA",
		"unit_price":           25000,
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "VACUNA ANTIRRABICA",
		"current_stock": numeric.FromInt(9),
	})
	client.AssertDatabaseHas("pets", db.Values{
		"name":              "LUNA",
		"current_weight_kg": numeric.MustParse("12.50"),
	})
}
