package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

// El admin puede cambiar nombre correo rol y estado
func TestAdminsCanUpdateUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)

	client.WithToken(token).
		PatchJSON("/api/v1/users/"+user.ID.String(), map[string]any{
			"name":      "usuario actualizado",
			"email":     "ACTUALIZADO@GRETA.COM",
			"role":      "veterinario",
			"is_active": false,
		}).
		AssertOK().
		AssertJSONPath("data.name", "USUARIO ACTUALIZADO").
		AssertJSONPath("data.email", "actualizado@greta.com").
		AssertJSONPath("data.role", "veterinario").
		AssertJSONPath("data.is_active", false)

	client.AssertDatabaseHas("users", db.Values{
		"id":        user.ID,
		"name":      "USUARIO ACTUALIZADO",
		"email":     "actualizado@greta.com",
		"role":      "veterinario",
		"is_active": false,
	})
}

// Un PATCH parcial solo cambia el campo que llega
func TestUsersUpdateKeepsOmittedFields(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)

	client.WithToken(token).
		PatchJSON("/api/v1/users/"+user.ID.String(), map[string]any{
			"name": "solo el nombre",
		}).
		AssertOK().
		AssertJSONPath("data.name", "SOLO EL NOMBRE").
		AssertJSONPath("data.email", user.Email).
		AssertJSONPath("data.role", string(user.Role)).
		AssertJSONPath("data.is_active", user.IsActive)
}

// Un usuario inactivo se puede volver a activar con el mismo PATCH
func TestAdminsCanReactivateUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User.State(factories.Inactive))

	client.WithToken(token).
		PatchJSON("/api/v1/users/"+user.ID.String(), map[string]any{
			"is_active": true,
		}).
		AssertOK().
		AssertJSONPath("data.is_active", true)

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK()
}

// El correo de otro usuario no se puede repetir
func TestUsersUpdateRejectsDuplicatedEmails(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.WithToken(token).
		PatchJSON("/api/v1/users/"+user.ID.String(), map[string]any{
			"email": other.Email,
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.email.0", "El correo ya está registrado")
}

// El rol tambien se valida al actualizar
func TestUsersUpdateValidatesTheRole(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)

	client.WithToken(token).
		PatchJSON("/api/v1/users/"+user.ID.String(), map[string]any{
			"role": "cliente",
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.role.0", "El rol debe ser admin, veterinario o propietario")
}

// Un rol distinto de admin no puede actualizar usuarios
func TestOnlyAdminsCanUpdateUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		PatchJSON("/api/v1/users/"+other.ID.String(), map[string]any{
			"name": "no deberia",
		}).
		AssertForbidden()
}
