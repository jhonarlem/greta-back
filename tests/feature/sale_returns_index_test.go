package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// El admin el veterinario emisor y el propietario ven las devoluciones de la venta
func TestSaleReturnsCanBeListedAndShown(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, _ := vetWithProfile(t, client)
	_, ownerToken, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))).
		AssertCreated()

	sale := latestSale(t, client)
	line := sale.Items[0]

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("primera", saleReturnLine(line.ID.String(), 0.5))).
		AssertCreated()

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("segunda", saleReturnLine(line.ID.String(), 0.5))).
		AssertCreated()

	client.WithToken(vetToken).
		GetJSON("/api/v1/sales/"+sale.ID.String()+"/returns").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.consecutive_number", "NC-0002").
		AssertJSONPath("data.0.reason", "SEGUNDA").
		AssertJSONPath("data.1.consecutive_number", "NC-0001")

	client.WithToken(ownerToken).
		GetJSON("/api/v1/sales/"+sale.ID.String()+"/returns").
		AssertOK().
		AssertJSONCount("data", 2)

	_, otherVetToken, _ := vetWithProfile(t, client)
	client.WithToken(otherVetToken).
		GetJSON("/api/v1/sales/"+sale.ID.String()+"/returns").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")

	first, err := model.Query[models.SaleReturn]().
		WhereEq("consecutive_number", "NC-0001").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la devolución: %v", err)
	}

	client.WithToken(ownerToken).
		GetJSON("/api/v1/sale-returns/"+first.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", first.ID.String()).
		AssertJSONPath("data.sale_consecutive_number", "POS-0001").
		AssertJSONPath("data.reason", "PRIMERA").
		AssertJSONCount("data.items", 1)

	_, otherOwnerToken, _ := ownerUser(t, client)
	client.WithToken(otherOwnerToken).
		GetJSON("/api/v1/sale-returns/" + first.ID.String()).
		AssertNotFound()

	admin := adminToken(t, client)
	client.WithToken(admin).
		GetJSON("/api/v1/sale-returns/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}
