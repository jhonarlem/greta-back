package feature_test

import (
	"testing"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

// El admin puede ver un usuario por su UUID
func TestAdminsCanShowUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)

	client.WithToken(token).
		GetJSON("/api/v1/users/"+user.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", user.ID.String()).
		AssertJSONPath("data.email", user.Email).
		AssertJSONMissingPath("data.password")
}

// Un rol distinto no puede ver usuarios
func TestOnlyAdminsCanShowUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		GetJSON("/api/v1/users/" + other.ID.String()).
		AssertForbidden()
}

// Un id que no existe responde 404
func TestShowReturnsNotFoundForMissingUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/users/no-existe").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}
