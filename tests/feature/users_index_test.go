package feature_test

import (
	"testing"

	"app/actions"
	"app/database/factories"
	"app/models"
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

// El listado se puede filtrar por rol y estado
func TestUsersCanBeFilteredByRoleAndActive(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	vet := client.Create(factories.User.State(factories.Veterinario))
	inactive := client.Create(factories.User.State(factories.Inactive))

	client.WithToken(token).
		GetJSON("/api/v1/users?role=veterinario").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", vet.ID.String())

	client.WithToken(token).
		GetJSON("/api/v1/users?active=false").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", inactive.ID.String())
}

// El listado se puede buscar por nombre o correo
func TestUsersCanBeSearchedByNameOrEmail(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	vet := client.Create(factories.User.State(factories.Veterinario), func(user *models.User) {
		user.Name = "LAURA RIOS"
		user.Email = "laura.rios@example.test"
	})
	client.Create(factories.User, func(user *models.User) {
		user.Name = "PEDRO PEREZ"
		user.Email = "pedro@example.test"
	})

	client.WithToken(token).
		GetJSON("/api/v1/users?search=riOS").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", vet.ID.String())

	client.WithToken(token).
		GetJSON("/api/v1/users?search=pedro@example").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.email", "pedro@example.test")
}

// Un rol desconocido devuelve un mensaje en español
func TestUsersRejectUnknownRoleFilter(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/users?role=cliente").
		AssertUnprocessable().
		AssertJSONPath("message", "El rol debe ser admin, veterinario o propietario")
}
