package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

// El admin desactiva a otro usuario y ese usuario ya no puede entrar
func TestAdminsCanDeactivateUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)

	client.WithToken(token).
		Delete("/api/v1/users/" + user.ID.String()).
		AssertNoContent()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_active": false})

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertForbidden().
		AssertJSONPath("message", "El usuario está inactivo")

	// Ademas de desactivarlo el DELETE revoca sus tokens activos
	userToken, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(userToken).
		GetJSON("/api/v1/auth/me").
		AssertUnauthorized()
}

// Un admin no puede desactivarse a si mismo
func TestAdminsCanNotDeactivateThemselves(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	token, _, err := actions.IssueToken(client.Context(), &admin, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		Delete("/api/v1/users/"+admin.ID.String()).
		AssertConflict().
		AssertJSONPath("message", "No puedes desactivar tu propio usuario")
}

// Un rol distinto no puede desactivar usuarios
func TestOnlyAdminsCanDeactivateUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		Delete("/api/v1/users/" + other.ID.String()).
		AssertForbidden()
}

// Un usuario que no existe responde 404
func TestDestroyReturnsNotFoundForMissingUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		Delete("/api/v1/users/no-existe").
		AssertNotFound()
}
