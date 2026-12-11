package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func seedThirdParties(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	municipality := client.Create(factories.Municipality, func(municipality *models.Municipality) {
		municipality.APIID = 41001
		municipality.Code = "41001"
		municipality.Name = "Neiva"
		municipality.Department = "Huila"
	})

	client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.Name = "JUAN PEREZ"
		party.DocumentNumber = "1001"
		party.IsOwner = true
		party.IsSupplier = false
	})
	client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.Name = "DISTRIBUIDORA SUR"
		party.DocumentNumber = "9001"
		party.IsOwner = false
		party.IsSupplier = true
	})
	client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.Name = "MARIA GOMEZ"
		party.DocumentNumber = "2001"
		party.IsOwner = false
		party.IsSupplier = false
		party.IsEmployee = true
	})
}

// El admin lista terceros y recibe el label del municipio
func TestAdminsCanListThirdParties(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	seedThirdParties(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/third-parties").
		AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.municipality_label", "Neiva - Huila")
}

// El listado se puede filtrar por rol
func TestThirdPartiesCanBeFilteredByRole(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	seedThirdParties(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/third-parties?role=supplier").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "DISTRIBUIDORA SUR")
}

// El listado se puede buscar por nombre o documento
func TestThirdPartiesCanBeSearched(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	seedThirdParties(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/third-parties?search=juan").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "JUAN PEREZ")

	client.WithToken(token).
		GetJSON("/api/v1/third-parties?search=9001").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "DISTRIBUIDORA SUR")
}

// Un rol desconocido devuelve un mensaje en español
func TestThirdPartiesRejectUnknownRoleFilter(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/third-parties?role=cliente").
		AssertUnprocessable().
		AssertJSONPath("message", "El rol debe ser propietario, proveedor o empleado")
}

// Solo el admin puede listar terceros
func TestOnlyAdminsCanListThirdParties(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		GetJSON("/api/v1/third-parties").
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token no se puede entrar
func TestThirdPartiesRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/third-parties").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
