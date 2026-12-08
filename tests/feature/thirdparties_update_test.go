package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func thirdPartyForUpdate(t *testing.T, client *laraveltest.Client) models.ThirdParty {
	t.Helper()

	municipality := client.Create(factories.Municipality, func(municipality *models.Municipality) {
		municipality.APIID = 41001
		municipality.Code = "41001"
		municipality.Name = "Neiva"
		municipality.Department = "Huila"
	})

	return client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.Name = "JUAN PEREZ"
		party.Email = new("juan@greta.com")
		party.Street = "CALLE 1"
		party.DocumentType = models.DocumentCC
		party.DocumentNumber = "1001"
		party.Company = nil
		party.DV = nil
	})
}

// Un PATCH parcial conserva los campos que no llegan
func TestAdminsCanUpdateThirdParties(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name":  "juan actualizado",
			"email": "NUEVO@GRETA.COM",
		}).
		AssertOK().
		AssertJSONPath("data.name", "JUAN ACTUALIZADO").
		AssertJSONPath("data.email", "nuevo@greta.com").
		AssertJSONPath("data.document_number", party.DocumentNumber).
		AssertJSONPath("data.municipality_label", "Neiva - Huila")

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":              party.ID,
		"name":            "JUAN ACTUALIZADO",
		"email":           "nuevo@greta.com",
		"document_number": party.DocumentNumber,
	})
}

// Se pueden agregar roles a un tercero existente
func TestThirdPartiesCanAddRoles(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"is_owner":    false,
			"is_supplier": true,
		}).
		AssertOK().
		AssertJSONPath("data.is_owner", false).
		AssertJSONPath("data.is_supplier", true)
}

// No se puede dejar un tercero sin roles
func TestThirdPartiesUpdateRequiresAtLeastOneRole(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"is_owner": false,
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El tercero debe tener al menos un rol")
}

// Cambiar a NIT exige empresa y DV
func TestThirdPartiesUpdateRequiresCompanyAndDVForNIT(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_type": "NIT",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La empresa es obligatoria para NIT")

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_type": "NIT",
			"company":       "mi empresa",
			"dv":            5,
		}).
		AssertOK().
		AssertJSONPath("data.document_type", "NIT").
		AssertJSONPath("data.company", "MI EMPRESA").
		AssertJSONPath("data.dv", 5)
}

// Una persona natural no puede tener empresa en el update
func TestThirdPartiesUpdateRejectsCompanyForNaturalPerson(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"company": "MI EMPRESA",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La empresa solo aplica para NIT")
}

// El documento sigue siendo unico al actualizar
func TestThirdPartiesUpdateRejectsDuplicatedDocuments(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	other := client.Create(factories.ThirdParty, func(other *models.ThirdParty) {
		other.DocumentNumber = "2002"
	})

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"document_number": other.DocumentNumber,
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.document_number.0", "El documento ya está registrado")
}

// Un rol distinto no puede actualizar terceros
func TestOnlyAdminsCanUpdateThirdParties(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	party := thirdPartyForUpdate(t, client)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"name": "no deberia",
		}).
		AssertForbidden()
}
