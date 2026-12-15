package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// La venta no se edita ni se borra
func TestSalesAreImmutable(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)
	sale := client.Create(factories.Sale)
	path := "/api/v1/sales/" + sale.ID.String()

	client.WithToken(token).
		PatchJSON(path, map[string]any{"total": 0}).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")

	client.WithToken(token).
		DeleteJSON(path).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")
}
