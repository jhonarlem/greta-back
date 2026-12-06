package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/database/factories"
	"app/handlers/apitokens"
	"app/support/tokens"
	"app/tests"
)

// El token plano solo debe existir en la respuesta del login
// En la base tiene que quedar el hash y no el valor que usa la SPA
func TestIssueTokenStoresOnlyTheHash(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	plain, token, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}
	if plain == "" {
		t.Fatal("el token plano llego vacio")
	}
	if token.TokenHash == plain {
		t.Fatal("el token plano quedo guardado en la base")
	}
	if token.TokenHash != tokens.Hash(plain) {
		t.Fatal("el hash guardado no corresponde al token")
	}

	client.AssertDatabaseHas("api_tokens", db.Values{"id": token.ID, "token_hash": tokens.Hash(plain)})
	client.AssertDatabaseMissing("api_tokens", db.Values{"token_hash": plain})
}

// El guard debe dejar pasar un token valido y devolver el usuario dueno
func TestBearerGuardAuthenticatesAValidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	plain, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+plain)
	request = request.WithContext(client.Context())

	got, err := apitokens.User(web.NewRequest(request).WithContext(client.Context()))
	if err != nil {
		t.Fatalf("el guard fallo: %v", err)
	}
	if got == nil || got.ID != user.ID {
		t.Fatal("el guard no devolvio el usuario del token")
	}
}

// Un token vencido no puede entrar aunque exista en la base
func TestBearerGuardRejectsAnExpiredToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	plain, _, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}

	client.Travel(8 * 24 * time.Hour)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+plain)
	request = request.WithContext(client.Context())

	got, err := apitokens.User(web.NewRequest(request).WithContext(client.Context()))
	if err != nil {
		t.Fatalf("el guard fallo: %v", err)
	}
	if got != nil {
		t.Fatal("el guard dejo entrar un token vencido")
	}
}

// Un token revocado o de un usuario inactivo tampoco puede entrar
func TestBearerGuardRejectsRevokedTokensAndInactiveUsers(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	plain, token, err := actions.IssueToken(client.Context(), &user, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token: %v", err)
	}
	if err := actions.RevokeToken(client.Context(), token); err != nil {
		t.Fatalf("no se pudo revocar el token: %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+plain)
	request = request.WithContext(client.Context())

	got, err := apitokens.User(web.NewRequest(request).WithContext(client.Context()))
	if err != nil {
		t.Fatalf("el guard fallo: %v", err)
	}
	if got != nil {
		t.Fatal("el guard dejo entrar un token revocado")
	}

	inactive := client.Create(factories.User.State(factories.Inactive))
	plain, _, err = actions.IssueToken(client.Context(), &inactive, "test")
	if err != nil {
		t.Fatalf("no se pudo crear el token del inactivo: %v", err)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.Header.Set("Authorization", "Bearer "+plain)
	request = request.WithContext(client.Context())

	got, err = apitokens.User(web.NewRequest(request).WithContext(client.Context()))
	if err != nil {
		t.Fatalf("el guard fallo: %v", err)
	}
	if got != nil {
		t.Fatal("el guard dejo entrar un usuario inactivo")
	}
}
