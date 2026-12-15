package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

func adminToken(t *testing.T, client *laraveltest.Client) string {
	t.Helper()

	admin := client.Create(factories.User.State(factories.Admin))
	token, _, err := actions.IssueToken(client.Context(), &admin, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	return token
}

// El admin crea un usuario con la clave hasheada
func TestAdminsCanCreateUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	password := testPassword()

	payload := map[string]any{
		"name":                  "usuario nuevo",
		"email":                 "NUEVO@GRETA.COM",
		"password":              password,
		"password_confirmation": password,
		"role":                  "veterinario",
	}

	client.WithToken(token).
		PostJSON("/api/v1/users", payload).
		AssertCreated().
		AssertJSONPath("data.name", "USUARIO NUEVO").
		AssertJSONPath("data.email", "nuevo@greta.com").
		AssertJSONPath("data.role", "veterinario").
		AssertJSONPath("data.is_active", true).
		AssertJSONMissingPath("data.password")

	client.AssertDatabaseHas("users", db.Values{
		"name":      "USUARIO NUEVO",
		"email":     "nuevo@greta.com",
		"role":      "veterinario",
		"is_active": true,
	})
	client.AssertDatabaseMissing("users", db.Values{"password": password})
}

// El admin puede crear un usuario inactivo desde el principio
func TestAdminsCanCreateInactiveUsers(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	password := testPassword()

	client.WithToken(token).
		PostJSON("/api/v1/users", map[string]any{
			"name":                  "Usuario Inactivo",
			"email":                 "inactivo@greta.com",
			"password":              password,
			"password_confirmation": password,
			"role":                  "propietario",
			"is_active":             false,
		}).
		AssertCreated().
		AssertJSONPath("data.is_active", false)
}

// Un booleano mal formado tambien debe responder en español
func TestUsersStoreRejectsInvalidActiveBoolean(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	password := testPassword()

	client.WithToken(token).
		PostJSON("/api/v1/users", map[string]any{
			"name":                  "usuario booleano",
			"email":                 "booleano@greta.com",
			"password":              password,
			"password_confirmation": password,
			"role":                  "propietario",
			"is_active":             "si",
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.is_active.0", "El campo activo debe ser verdadero o falso")
}

// El correo no se puede repetir
func TestUsersStoreRejectsDuplicatedEmails(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	existing := client.Create(factories.User)
	password := testPassword()

	client.WithToken(token).
		PostJSON("/api/v1/users", map[string]any{
			"name":                  "Otro Usuario",
			"email":                 existing.Email,
			"password":              password,
			"password_confirmation": password,
			"role":                  "propietario",
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.email.0", "El correo ya está registrado")
}

// El rol y la clave tambien se validan
func TestUsersStoreValidatesRoleAndPassword(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	shortPassword := testPassword()[:7]

	client.WithToken(token).
		PostJSON("/api/v1/users", map[string]any{
			"name":                  "Usuario Malo",
			"email":                 "malo@greta.com",
			"password":              shortPassword,
			"password_confirmation": shortPassword,
			"role":                  "cliente",
		}).
		AssertUnprocessable().
		AssertJSONPath("errors.role.0", "El rol debe ser admin, veterinario o propietario").
		AssertJSONPath("errors.password.0", "La contraseña debe tener al menos 8 caracteres")
}

// Un rol distinto de admin no puede crear usuarios
func TestOnlyAdminsCanCreateUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.WithToken(token).
		PostJSON("/api/v1/users", map[string]any{}).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}
