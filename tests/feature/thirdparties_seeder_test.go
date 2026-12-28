package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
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

	client.AssertDatabaseCount("third_parties", 50)
	client.AssertDatabaseCount("users", 40)
	client.AssertDatabaseHas("third_parties", db.Values{
		"document_number": "1032456789",
		"name":            "LAURA MARTINEZ",
		"is_owner":        true,
	})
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

	ownerUser, err := model.Query[models.User]().
		WhereEq("email", "propietario@greta.com").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró el usuario propietario: %v", err)
	}

	juan, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", "1020304050").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró a Juan Perez: %v", err)
	}
	if juan.UserID == nil || *juan.UserID != ownerUser.ID {
		t.Fatalf("Juan Perez no quedó vinculado al usuario propietario")
	}
}

// Si Juan Perez ya existe sin usuario, el seeder corrige el enlace
func TestThirdPartiesSeederFixesAnExistingOwnerLink(t *testing.T) {
	client := tests.New(t)
	client.Seed("municipalities")

	municipality, err := model.Query[models.Municipality]().
		WhereEq("code", "41001").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró Neiva: %v", err)
	}

	client.Create(factories.ThirdParty, func(party *models.ThirdParty) {
		party.DocumentType = models.DocumentCC
		party.DocumentNumber = "1020304050"
		party.UserID = nil
		party.IsOwner = true
		party.IsSupplier = false
		party.IsEmployee = false
		party.IsActive = true
		party.MunicipalityID = municipality.ID
	})

	client.Seed("third_parties")

	ownerUser, err := model.Query[models.User]().
		WhereEq("email", "propietario@greta.com").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró el usuario propietario: %v", err)
	}

	juan, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", "1020304050").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró a Juan Perez: %v", err)
	}
	if juan.UserID == nil || *juan.UserID != ownerUser.ID {
		t.Fatalf("el seeder no corrigió el enlace del propietario existente")
	}
}
