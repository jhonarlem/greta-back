package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// Este test hace el flujo completo login me logout y me otra vez
// Asi comprobamos que el guard y la revocacion funcionan por HTTP
func TestAuthFlowWithLoginMeAndLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	login := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK().JSON[loginResponse]()

	if login.Data.Token == "" {
		t.Fatal("el login no devolvio token")
	}

	client.WithToken(login.Data.Token).
		GetJSON("/api/v1/auth/me").
		AssertOK().
		AssertJSONPath("data.id", user.ID.String()).
		AssertJSONPath("data.email", user.Email).
		AssertJSONPath("data.role", string(user.Role)).
		AssertJSONMissingPath("data.password")

	client.WithToken(login.Data.Token).
		PostJSON("/api/v1/auth/logout", nil).
		AssertNoContent()

	client.WithToken(login.Data.Token).
		GetJSON("/api/v1/auth/me").
		AssertUnauthorized()
}

// Sin token el guard debe cortar antes de llegar al handler
func TestMeRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/auth/me").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}

// El logout tambien exige un token valido
func TestLogoutRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/logout", nil).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
