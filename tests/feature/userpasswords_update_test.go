package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

// El admin cambia la clave y la clave vieja deja de servir
func TestAdminsCanChangeUserPasswords(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)
	password := testPassword()

	client.WithToken(token).
		PutJSON("/api/v1/users/"+user.ID.String()+"/password", map[string]any{
			"password":              password,
			"password_confirmation": password,
		}).
		AssertNoContent()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": password,
	}).AssertOK()

	client.AssertDatabaseMissing("users", db.Values{"password": password})
}

// La clave y su confirmacion tienen que coincidir
func TestUserPasswordChangeRequiresConfirmation(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)
	password := testPassword()
	other := testPassword()

	client.WithToken(token).
		PutJSON("/api/v1/users/"+user.ID.String()+"/password", map[string]any{
			"password":              password,
			"password_confirmation": other,
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.password.0", "La confirmación de la contraseña no coincide")
}

// La clave nueva tambien tiene minimo
func TestUserPasswordChangeRequiresEightCharacters(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	user := client.Create(factories.User)
	shortPassword := testPassword()[:7]

	client.WithToken(token).
		PutJSON("/api/v1/users/"+user.ID.String()+"/password", map[string]any{
			"password":              shortPassword,
			"password_confirmation": shortPassword,
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.password.0", "La contraseña debe tener al menos 8 caracteres")
}

// Un rol distinto no puede cambiar claves
func TestOnlyAdminsCanChangeUserPasswords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	password := testPassword()

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		PutJSON("/api/v1/users/"+other.ID.String()+"/password", map[string]any{
			"password":              password,
			"password_confirmation": password,
		}).
		AssertForbidden()
}

// Un usuario que no existe responde 404
func TestUserPasswordChangeReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	password := testPassword()

	client.WithToken(token).
		PutJSON("/api/v1/users/no-existe/password", map[string]any{
			"password":              password,
			"password_confirmation": password,
		}).
		AssertNotFound()
}
