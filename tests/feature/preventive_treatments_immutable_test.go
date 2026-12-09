package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El tratamiento es append-only: no se edita ni se borra
func TestPreventiveTreatmentsAreImmutable(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	treatment := client.Create(factories.PreventiveTreatment)
	path := "/api/v1/preventive-treatments/" + treatment.ID.String()

	client.WithToken(token).
		PatchJSON(path, map[string]any{"notes": "cambio"}).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")

	client.WithToken(token).
		DeleteJSON(path).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")
}
