package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja propietario proveedor y empleado sin duplicar
func TestThirdPartiesSeederCreatesTheBaseRecords(t *testing.T) {
	client := tests.New(t)

	client.Seed("third_parties").Seed("third_parties")

	client.AssertDatabaseCount("third_parties", 3)
	client.AssertDatabaseHas("third_parties", db.Values{
		"document_number": "1020304050",
		"name":            "JUAN PEREZ",
		"is_owner":        true,
		"is_supplier":     false,
		"is_employee":     false,
		"is_active":       true,
	})
	client.AssertDatabaseHas("third_parties", db.Values{
		"document_number": "900123456",
		"company":         "DISTRIBUIDORA SUR SAS",
		"is_supplier":     true,
	})
	client.AssertDatabaseHas("third_parties", db.Values{
		"document_number": "1020304051",
		"name":            "MARIA GOMEZ",
		"is_employee":     true,
	})
}
