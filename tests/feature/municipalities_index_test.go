package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func seedMunicipalitiesForSearch(t *testing.T, client *laraveltest.Client) string {
	t.Helper()

	user := client.Create(factories.User)
	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.Create(factories.Municipality, func(municipality *models.Municipality) {
		municipality.APIID = 41001
		municipality.Code = "41001"
		municipality.Name = "Neiva"
		municipality.Department = "Huila"
	})
	client.Create(factories.Municipality, func(municipality *models.Municipality) {
		municipality.APIID = 11001
		municipality.Code = "11001"
		municipality.Name = "Bogota"
		municipality.Department = "Cundinamarca"
	})

	return token
}

// La busqueda encuentra por municipio y devuelve el label listo
func TestMunicipalitiesSearchByName(t *testing.T) {
	client := tests.New(t)
	token := seedMunicipalitiesForSearch(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/municipalities?search=neiva").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "Neiva").
		AssertJSONPath("data.0.department", "Huila").
		AssertJSONPath("data.0.label", "Neiva - Huila")
}

// La busqueda encuentra por departamento
func TestMunicipalitiesSearchByDepartment(t *testing.T) {
	client := tests.New(t)
	token := seedMunicipalitiesForSearch(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/municipalities?search=huila").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.label", "Neiva - Huila")
}

// La busqueda acepta municipio y departamento juntos y no distingue mayusculas
func TestMunicipalitiesSearchAcceptsSeveralWords(t *testing.T) {
	client := tests.New(t)
	token := seedMunicipalitiesForSearch(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/municipalities?search=NEIVA%20-%20HUILA").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.label", "Neiva - Huila")
}

// El catalogo exige autenticacion
func TestMunicipalitiesRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/municipalities").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
