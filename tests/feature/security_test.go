package feature_test

import (
	"testing"

	"app/tests"
)

// El login tiene un limite estricto por IP
func TestLoginIsThrottledByIP(t *testing.T) {
	client := tests.New(t)
	payload := map[string]any{
		"email":    "admin@greta.com",
		"password": "clave-incorrecta",
	}

	for i := 0; i < 5; i++ {
		client.PostJSON("/api/v1/auth/login", payload).
			AssertUnauthorized().
			AssertHeader("X-RateLimit-Limit", "5")
	}

	client.PostJSON("/api/v1/auth/login", payload).
		AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").
		AssertJSONPath("message", "Demasiadas solicitudes")
}

// Las rutas autenticadas tienen el limite general por usuario
func TestAuthenticatedAPISendsRateLimitHeaders(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/auth/me").
		AssertOK().
		AssertHeader("X-RateLimit-Limit", "120").
		AssertHeaderPresent("X-RateLimit-Remaining")
}

// Las respuestas de usuarios no exponen la clave ni los hashes de tokens
func TestUserResponsesDoNotExposeSecrets(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/auth/me").
		AssertOK().
		AssertDontSee("\"password\"").
		AssertDontSee("token_hash").
		AssertDontSee("remember_token")

	client.WithToken(token).
		GetJSON("/api/v1/users").
		AssertOK().
		AssertDontSee("\"password\"").
		AssertDontSee("token_hash").
		AssertDontSee("remember_token")
}

// Veterinarios y propietarios no entran a las rutas de admin
func TestNonAdminsCannotAccessAdminRoutes(t *testing.T) {
	client := tests.New(t)
	_, vetToken, _ := vetWithProfile(t, client)
	_, ownerToken, _ := ownerUser(t, client)

	for _, token := range []string{vetToken, ownerToken} {
		client.WithToken(token).
			GetJSON("/api/v1/users").
			AssertForbidden().
			AssertJSONPath("message", "No autorizado")

		client.WithToken(token).
			GetJSON("/api/v1/third-parties").
			AssertForbidden().
			AssertJSONPath("message", "No autorizado")
	}
}
