package feature_test

import (
	"testing"

	"app/tests"
)

// El contrato OpenAPI se sirve sin token y trae las rutas principales
func TestOpenAPISpecIsServed(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/v1/openapi.yaml").
		AssertOK().
		AssertSee("openapi: 3.0.3").
		AssertSee("/sales/{sale}/returns:").
		AssertSee("/sale-returns/{saleReturn}:").
		AssertSee("bearerAuth")
}

// Swagger UI se sirve sin token y apunta al spec
func TestSwaggerUIIsServed(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/v1/docs").
		AssertOK().
		AssertSee("SwaggerUIBundle").
		AssertSee("/api/v1/openapi.yaml")
}
