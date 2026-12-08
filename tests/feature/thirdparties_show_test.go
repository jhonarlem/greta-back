package feature_test

import (
	"testing"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin ve un tercero por su UUID
func TestAdminsCanShowThirdParties(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	municipality := client.Create(factories.Municipality, func(municipality *models.Municipality) {
		municipality.APIID = 41001
		municipality.Code = "41001"
		municipality.Name = "Neiva"
		municipality.Department = "Huila"
	})
	party := client.Create(factories.ThirdParty.For("municipality", municipality), func(party *models.ThirdParty) {
		party.Name = "JUAN PEREZ"
	})

	client.WithToken(token).
		GetJSON("/api/v1/third-parties/"+party.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", party.ID.String()).
		AssertJSONPath("data.name", "JUAN PEREZ").
		AssertJSONPath("data.municipality_label", "Neiva - Huila")
}

// Un rol distinto no puede ver terceros
func TestOnlyAdminsCanShowThirdParties(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	party := client.Create(factories.ThirdParty)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		GetJSON("/api/v1/third-parties/" + party.ID.String()).
		AssertForbidden()
}

// Un tercero que no existe responde 404
func TestThirdPartiesShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/third-parties/no-existe").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}
