package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/support/tokens"
	"app/tests"
)

type loginResponse struct {
	Data struct {
		Token     string `json:"token"`
		TokenType string `json:"token_type"`
		ExpiresAt string `json:"expires_at"`
		User      struct {
			Email string `json:"email"`
		} `json:"user"`
	} `json:"data"`
}

// El login devuelve el token plano una sola vez y guarda el hash en la base
func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	response := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK()

	login := response.JSON[loginResponse]()
	if login.Data.Token == "" {
		t.Fatal("el login no devolvio token")
	}
	if login.Data.TokenType != "Bearer" {
		t.Fatalf("se esperaba Bearer y llego %s", login.Data.TokenType)
	}
	if login.Data.ExpiresAt == "" {
		t.Fatal("el login no devolvio la expiracion")
	}
	if login.Data.User.Email != user.Email {
		t.Fatal("el login devolvio otro usuario")
	}

	client.AssertDatabaseHas("api_tokens", db.Values{
		"user_id":    user.ID,
		"token_hash": tokens.Hash(login.Data.Token),
	})
	response.AssertJSONMissingPath("data.user.password")
}

// Una clave mala no debe entregar token
func TestUsersCanNotLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "otra-clave",
	}).AssertUnauthorized().
		AssertJSONPath("message", "Credenciales inválidas")
}

// Un usuario inactivo no debe poder entrar aunque tenga la clave correcta
func TestInactiveUsersCanNotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactive))

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertForbidden().
		AssertJSONPath("message", "El usuario está inactivo")
}

// Un correo que no existe responde igual que una clave mala para no revelar cuentas
func TestUnknownUsersGetTheSameLoginError(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "nadie@greta.com",
		"password": "password",
	}).AssertUnauthorized()
}

// Los mensajes de validacion salen en español
func TestLoginValidationMessagesAreInSpanish(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/login", map[string]any{}).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo correo es obligatorio (y 1 error más)").
		AssertJSONPath("errors.email.0", "El campo correo es obligatorio").
		AssertJSONPath("errors.password.0", "El campo contraseña es obligatorio")

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "no-es-un-correo",
		"password": "password",
	}).AssertUnprocessable().
		AssertJSONPath("errors.email.0", "El campo correo debe ser un correo válido")
}

// Los errores simples de HTTP tambien salen en español
func TestGenericHTTPErrorsAreInSpanish(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/no-existe").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// El correo se normaliza a minusculas antes de buscar el usuario
func TestLoginNormalizesTheEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    strings.ToUpper(user.Email),
		"password": "password",
	}).AssertOK()
}
