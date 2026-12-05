package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheAPIAllowsConfiguredCORSOrigins(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CORS_ALLOWED_ORIGINS": "https://spa.test",
	}))

	preflight := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	preflight.Header.Set("Origin", "https://spa.test")
	preflight.Header.Set("Access-Control-Request-Method", http.MethodPost)
	preflight.Header.Set("Access-Control-Request-Headers", "authorization,content-type")

	client.Do(preflight).
		AssertNoContent().
		AssertHeader("Access-Control-Allow-Origin", "https://spa.test").
		AssertHeader("Access-Control-Allow-Methods", http.MethodPost)

	client.WithHeader("Origin", "https://spa.test").
		GetJSON("/api/v1/version").
		AssertOK().
		AssertHeader("Access-Control-Allow-Origin", "https://spa.test")
}

func TestTheAPIRejectsUnknownCORSOrigins(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"CORS_ALLOWED_ORIGINS": "https://spa.test",
	}))

	preflight := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	preflight.Header.Set("Origin", "https://evil.test")
	preflight.Header.Set("Access-Control-Request-Method", http.MethodPost)

	client.Do(preflight).AssertHeaderMissing("Access-Control-Allow-Origin")
}
