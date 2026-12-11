package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja tres citas de prueba sin duplicar
func TestAppointmentsSeederCreatesTheBaseRecords(t *testing.T) {
	client := tests.New(t)

	client.Seed("appointments").Seed("appointments")

	client.AssertDatabaseCount("appointments", 3)
	client.AssertDatabaseHas("appointments", db.Values{
		"reason": "CONSULTA GENERAL",
		"status": "programada",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"reason": "VACUNACION",
		"status": "programada",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"reason": "CONTROL",
		"status": "completada",
	})
}
