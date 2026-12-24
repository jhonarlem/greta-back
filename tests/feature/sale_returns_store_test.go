package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Una devolución parcial reparte descuento e IVA y no cambia la venta original
func TestPartialSaleReturnsRefundProportionallyAndKeepTheSalePaid(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	vet, vetToken, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)

	payload := directSalePayload(party.ID.String(), product.ID.String(), 2, cashPayment(58000, 58000))
	payload["items"] = []any{directSaleItem(product.ID.String(), 2, 2000)}

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", payload).
		AssertCreated().
		AssertJSONPath("data.total", 58000)

	sale := latestSale(t, client)
	line := sale.Items[0]

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("producto vencido", saleReturnLine(line.ID.String(), 1))).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "NC-0001").
		AssertJSONPath("data.sale_consecutive_number", "POS-0001").
		AssertJSONPath("data.reason", "PRODUCTO VENCIDO").
		AssertJSONPath("data.refund_method", "efectivo").
		AssertJSONPath("data.refund_subtotal", 24369.75).
		AssertJSONPath("data.refund_discount_total", 1000).
		AssertJSONPath("data.refund_tax_total", 4630.25).
		AssertJSONPath("data.refund_total", 29000).
		AssertJSONPath("data.correction_concept_code", 1).
		AssertJSONPath("data.customization_id", 20).
		AssertJSONPath("data.bill_number", nil).
		AssertJSONPath("data.is_electronic", false).
		AssertJSONPath("data.electronic_status", "no_aplica").
		AssertJSONPath("data.electronic_number", nil).
		AssertJSONPath("data.electronic_attempts", 0).
		AssertJSONPath("data.processed_by_user_id", vet.ID.String()).
		AssertJSONCount("data.items", 1).
		AssertJSONPath("data.items.0.sale_item_id", line.ID.String()).
		AssertJSONPath("data.items.0.quantity", "1.00").
		AssertJSONPath("data.items.0.unit_price", 30000).
		AssertJSONPath("data.items.0.discount", 1000).
		AssertJSONPath("data.items.0.tax_type", "gravado").
		AssertJSONPath("data.items.0.tax_rate", 19).
		AssertJSONPath("data.items.0.base_total", 24369.75).
		AssertJSONPath("data.items.0.tax_total", 4630.25).
		AssertJSONPath("data.items.0.total", 29000)

	first, err := model.Query[models.SaleReturn]().
		WhereEq("consecutive_number", "NC-0001").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la devolución: %v", err)
	}
	if first.ReferenceCode != nil {
		t.Fatalf("la devolución del POS no debe llevar código de referencia: %v", first.ReferenceCode)
	}

	client.AssertDatabaseHas("sales", db.Values{"id": sale.ID, "status": "pagado"})
	client.AssertDatabaseCount("sale_returns", 1)
	client.AssertDatabaseCount("sale_return_items", 1)
	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(9),
	})

	client.WithToken(vetToken).
		GetJSON("/api/v1/sales/"+sale.ID.String()).
		AssertOK().
		AssertJSONPath("data.status", "pagado").
		AssertJSONPath("data.refunded_total", 29000).
		AssertJSONCount("data.returns", 1).
		AssertJSONPath("data.returns.0.consecutive_number", "NC-0001").
		AssertJSONPath("data.items.0.returned_quantity", "1.00").
		AssertJSONPath("data.items.0.returnable_quantity", "1.00")

	admin := adminToken(t, client)
	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "prueba"}).
		AssertConflict().
		AssertJSONPath("message", "No puedes anular una venta que tiene devoluciones")

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("segunda parte", saleReturnLine(line.ID.String(), 1))).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "NC-0002").
		AssertJSONPath("data.refund_subtotal", 24369.75).
		AssertJSONPath("data.refund_discount_total", 1000).
		AssertJSONPath("data.refund_tax_total", 4630.25).
		AssertJSONPath("data.refund_total", 29000).
		AssertJSONPath("data.correction_concept_code", 1)

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(10),
	})

	client.WithToken(vetToken).
		GetJSON("/api/v1/sales/"+sale.ID.String()).
		AssertOK().
		AssertJSONPath("data.refunded_total", 58000).
		AssertJSONCount("data.returns", 2).
		AssertJSONPath("data.items.0.returned_quantity", "2.00").
		AssertJSONPath("data.items.0.returnable_quantity", "0.00")

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("sobra", saleReturnLine(line.ID.String(), 0.01))).
		AssertUnprocessable().
		AssertJSONPath("message", "La cantidad a devolver supera lo pendiente de la línea")
}

// Las líneas repetidas se agrupan y el total devuelto cuadra exacto
func TestSaleReturnsGroupRepeatedLines(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(30000, 30000))).
		AssertCreated()

	sale := latestSale(t, client)
	line := sale.Items[0]

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload(
			"linea repetida",
			saleReturnLine(line.ID.String(), 0.5),
			saleReturnLine(line.ID.String(), 0.5),
		)).
		AssertCreated().
		AssertJSONCount("data.items", 1).
		AssertJSONPath("data.items.0.quantity", "1.00").
		AssertJSONPath("data.refund_subtotal", 25210.08).
		AssertJSONPath("data.refund_tax_total", 4789.92).
		AssertJSONPath("data.refund_total", 30000).
		AssertJSONPath("data.correction_concept_code", 2).
		AssertJSONPath("data.correction_concept_name", "Anulación de factura electrónica")
}

// En una venta de consulta la devolución también repone el stock
func TestSaleReturnsRestoreStockForConsultationSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, profile, product, numeric.MustParse("2.00"))

	if err := model.Update(client.Context(), &product, db.Values{
		"current_stock": numeric.FromInt(8),
	}); err != nil {
		t.Fatalf("no se pudo simular el descuento de la consulta: %v", err)
	}

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", consultationSalePayload(consultation.ID.String(), cashPayment(60000, 60000))).
		AssertCreated()

	sale := latestSale(t, client)
	line := sale.Items[0]

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(8),
	})

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("devolucion consulta", saleReturnLine(line.ID.String(), 1))).
		AssertCreated().
		AssertJSONPath("data.refund_total", 30000)

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(9),
	})
	client.AssertDatabaseHas("sales", db.Values{"id": sale.ID, "status": "pagado"})
}

// Una venta anulada no acepta devoluciones
func TestVoidedSalesCannotBeReturned(t *testing.T) {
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

	admin := adminToken(t, client)
	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "prueba"}).
		AssertOK()

	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("anulada", saleReturnLine(line.ID.String(), 1))).
		AssertConflict().
		AssertJSONPath("message", "No puedes devolver una venta anulada")

	client.AssertDatabaseCount("sale_returns", 0)
}

// Solo el admin o el veterinario que emitió la venta procesan devoluciones
func TestSaleReturnsRequireAdminOrTheIssuingVet(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, issuingToken, _ := vetWithProfile(t, client)
	_, otherToken, _ := vetWithProfile(t, client)
	_, ownerToken, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)
	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))

	client.WithToken(issuingToken).
		PostJSON("/api/v1/sales", payload).
		AssertCreated()
	saleA := latestSale(t, client)

	client.WithToken(issuingToken).
		PostJSON("/api/v1/sales", payload).
		AssertCreated()
	saleB := latestSale(t, client)

	lineA := saleA.Items[0]
	lineB := saleB.Items[0]

	client.WithToken(otherToken).
		PostJSON("/api/v1/sales/"+saleA.ID.String()+"/returns", saleReturnPayload("ajena", saleReturnLine(lineA.ID.String(), 1))).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")

	client.WithToken(ownerToken).
		PostJSON("/api/v1/sales/"+saleA.ID.String()+"/returns", saleReturnPayload("propietario", saleReturnLine(lineA.ID.String(), 1))).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")

	client.WithToken(issuingToken).
		PostJSON("/api/v1/sales/"+saleA.ID.String()+"/returns", saleReturnPayload("emisor", saleReturnLine(lineA.ID.String(), 1))).
		AssertCreated()

	admin := adminToken(t, client)
	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+saleB.ID.String()+"/returns", saleReturnPayload("admin", saleReturnLine(lineB.ID.String(), 1))).
		AssertCreated()

	client.AssertDatabaseCount("sale_returns", 2)
}

// Una venta electronica aceptada se devuelve con los datos de la nota credito
func TestElectronicSaleReturnsGetCreditNoteData(t *testing.T) {
	client := tests.New(t)
	electronicClinicSettings(t, client)
	_, vetToken, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))).
		AssertCreated()

	sale := latestSale(t, client)
	line := sale.Items[0]

	if err := model.Update(client.Context(), &sale, db.Values{
		"is_electronic":     true,
		"electronic_status": models.ElectronicAceptada,
		"electronic_number": "FE-1",
		"reference_code":    "FE-1",
	}); err != nil {
		t.Fatalf("no se pudo marcar la venta como electrónica: %v", err)
	}

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/returns", saleReturnPayload("dian", saleReturnLine(line.ID.String(), 1))).
		AssertCreated().
		AssertJSONPath("data.is_electronic", true).
		AssertJSONPath("data.electronic_status", "no_enviada").
		AssertJSONPath("data.correction_concept_code", 2).
		AssertJSONPath("data.bill_number", "FE-1").
		AssertJSONPath("data.refund_total", 20000)

	returned, err := model.Query[models.SaleReturn]().First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la devolución: %v", err)
	}
	if returned.ReferenceCode == nil || !strings.HasPrefix(*returned.ReferenceCode, "NC-") {
		t.Fatalf("el código de referencia de la nota crédito es inválido: %v", returned.ReferenceCode)
	}
}

// La línea debe pertenecer a la venta que se está devolviendo
func TestSaleReturnsRejectItemsFromAnotherSale(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)
	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", payload).
		AssertCreated()
	saleA := latestSale(t, client)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", payload).
		AssertCreated()
	saleB := latestSale(t, client)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+saleA.ID.String()+"/returns", saleReturnPayload("linea ajena", saleReturnLine(saleB.Items[0].ID.String(), 1))).
		AssertUnprocessable().
		AssertJSONPath("message", "La línea no pertenece a esta venta")

	client.AssertDatabaseCount("sale_returns", 0)
}

// La devolución exige motivo líneas y autenticación
func TestSaleReturnsRequireReasonItemsAndAuthentication(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	admin := adminToken(t, client)
	sale := client.Create(factories.Sale)
	path := "/api/v1/sales/" + sale.ID.String() + "/returns"

	client.WithToken(admin).
		PostJSON(path, map[string]any{
			"items": []any{saleReturnLine("00000000-0000-0000-0000-000000000000", 1)},
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo motivo es obligatorio")

	client.WithToken(admin).
		PostJSON(path, map[string]any{
			"reason": "prueba",
			"items":  []any{},
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "Agrega al menos una línea para devolver")

	client.PostJSON(path, map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
