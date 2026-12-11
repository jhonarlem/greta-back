package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

// El admin desactiva un tercero y lo puede volver a activar
func TestAdminsCanDeactivateThirdParties(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	party := thirdPartyForUpdate(t, client)

	client.WithToken(token).
		Delete("/api/v1/third-parties/" + party.ID.String()).
		AssertNoContent()

	client.AssertDatabaseHas("third_parties", db.Values{
		"id":        party.ID,
		"is_active": false,
	})

	client.WithToken(token).
		GetJSON("/api/v1/third-parties?active=false").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", party.ID.String())

	client.WithToken(token).
		PatchJSON("/api/v1/third-parties/"+party.ID.String(), map[string]any{
			"is_active": true,
		}).
		AssertOK().
		AssertJSONPath("data.is_active", true)
}

// Un rol distinto no puede desactivar terceros
func TestOnlyAdminsCanDeactivateThirdParties(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	party := thirdPartyForUpdate(t, client)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		Delete("/api/v1/third-parties/" + party.ID.String()).
		AssertForbidden()
}

// Un tercero que no existe responde 404
func TestThirdPartiesDestroyReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		Delete("/api/v1/third-parties/no-existe").
		AssertNotFound()
}
