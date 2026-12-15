package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// La devolución no se edita ni se borra
func TestSaleReturnsAreImmutable(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))).
		AssertCreated()

	sale := latestSale(t, client)
	line := sale.Items[0]

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("prueba", saleReturnLine(line.ID.String(), 1))).
		AssertCreated()

	saleReturn, err := model.Query[models.SaleReturn]().
		WhereEq("consecutive_number", "NC-0001").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la devolución: %v", err)
	}

	admin := adminToken(t, client)
	path := "/api/v1/sale-returns/" + saleReturn.ID.String()

	client.WithToken(admin).
		PatchJSON(path, map[string]any{"reason": "cambio"}).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")

	client.WithToken(admin).
		DeleteJSON(path).
		AssertMethodNotAllowed().
		AssertJSONPath("message", "Método no permitido")
}
