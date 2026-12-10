package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// El seeder deja propietario proveedor empleado y consumidor final sin duplicar
func TestThirdPartiesSeederCreatesTheBaseRecords(t *testing.T) {
	client := tests.New(t)

	client.Seed("third_parties").Seed("third_parties")

	consumidorMunicipality, err := model.Query[models.Municipality]().
		WhereEq("api_id", 685).
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró el municipio del consumidor final: %v", err)
	}

	client.AssertDatabaseCount("third_parties", 4)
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
	client.AssertDatabaseHas("third_parties", db.Values{
		"document_number":   "222222222222",
		"document_type":     "CC",
		"name":              "CONSUMIDOR FINAL",
		"email":             "notiene@notiene.com",
		"cellphone":         "0000000000",
		"municipality_id":   consumidorMunicipality.ID,
		"organization_type": "PERSONA NATURAL",
		"tribute":           "NO APLICA",
		"is_owner":          true,
		"is_active":         true,
	})
}
