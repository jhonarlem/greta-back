package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// La consulta es append-only: no se edita ni se borra
func TestConsultationsAreImmutable(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	consultation := client.Create(factories.Consultation)
	path := "/api/v1/consultations/" + consultation.ID.String()

	client.WithToken(token).
		PatchJSON(path, map[string]any{"reason": "cambio"}).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")

	client.WithToken(token).
		DeleteJSON(path).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")
}
