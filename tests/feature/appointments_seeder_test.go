package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja una agenda completa de dias pasados, hoy y proximos dias sin duplicar.
func TestAppointmentsSeederCreatesTheBaseRecords(t *testing.T) {
	client := tests.New(t)

	client.Seed("appointments").Seed("appointments")

	client.AssertDatabaseCount("appointments", 84)
	client.AssertDatabaseHas("appointments", db.Values{
		"reason": "CONSULTA GENERAL",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"reason": "VACUNACION",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"reason": "DESPARASITACION",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"status": "programada",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"status": "completada",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"status": "cancelada",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"status": "no_asistio",
	})
	client.AssertDatabaseHas("appointments", db.Values{
		"status": "en_atencion",
	})
}
