package feature_test

import (
	"testing"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

// Solo el admin puede listar usuarios
func TestAdminsCanListUsers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.User)
	client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &admin, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		GetJSON("/api/v1/users").
		AssertOK().
		AssertJSONCount("data", 3)
}

// Un rol distinto no puede entrar al listado
func TestOnlyAdminsCanListUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		GetJSON("/api/v1/users").
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token ni siquiera llega al middleware de rol
func TestUsersIndexRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/users").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
