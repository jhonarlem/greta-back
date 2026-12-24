package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El veterinario vende una consulta con pago en efectivo
func TestVetsCanSellConsultations(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, profile, product, numeric.MustParse("1.00"))

	owner, err := model.Find[models.ThirdParty](client.Context(), pet.OwnerID)
	if err != nil {
		t.Fatalf("no se encontró el propietario: %v", err)
	}

	client.WithToken(token).
		PostJSON("/api/v1/sales", consultationSalePayload(consultation.ID.String(), cashPayment(30000, 50000))).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "POS-0001").
		AssertJSONPath("data.consultation_id", consultation.ID.String()).
		AssertJSONPath("data.pet_id", pet.ID.String()).
		AssertJSONPath("data.owner_id", pet.OwnerID.String()).
		AssertJSONPath("data.owner.name", owner.Name).
		AssertJSONPath("data.owner.document_number", owner.DocumentNumber).
		AssertJSONPath("data.status", "pagado").
		AssertJSONPath("data.payment_type", "efectivo").
		AssertJSONPath("data.subtotal", 25210.08).
		AssertJSONPath("data.discount_total", 0).
		AssertJSONPath("data.tax_total", 4789.92).
		AssertJSONPath("data.total", 30000).
		AssertJSONPath("data.is_electronic", false).
		AssertJSONPath("data.electronic_status", "no_aplica").
		AssertJSONPath("data.electronic_number", nil).
		AssertJSONPath("data.cufe", nil).
		AssertJSONPath("data.qr_code_value", nil).
		AssertJSONPath("data.reference_code", nil).
		AssertJSONCount("data.items", 1).
		AssertJSONPath("data.items.0.sku", product.SKU).
		AssertJSONPath("data.items.0.quantity", "1.00").
		AssertJSONPath("data.items.0.unit_price", 30000).
		AssertJSONPath("data.items.0.discount", 0).
		AssertJSONPath("data.items.0.discount_rate", "0.00").
		AssertJSONPath("data.items.0.tax_type", "gravado").
		AssertJSONPath("data.items.0.tax_rate", 19).
		AssertJSONPath("data.items.0.base_total", 25210.08).
		AssertJSONPath("data.items.0.tax_total", 4789.92).
		AssertJSONPath("data.items.0.total", 30000).
		AssertJSONCount("data.payments", 1).
		AssertJSONPath("data.payments.0.method", "efectivo").
		AssertJSONPath("data.payments.0.amount", 30000).
		AssertJSONPath("data.payments.0.received", 50000).
		AssertJSONPath("data.payments.0.change", 20000)

	client.AssertDatabaseCount("sales", 1)
	client.AssertDatabaseCount("sale_items", 1)
	client.AssertDatabaseCount("sale_payments", 1)
	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(10),
	})
}

// La venta directa a un propietario registrado descuenta stock
func TestDirectSalesToRegisteredOwnersDecrementStock(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 2, cardPayment(40000, "AUTH-1"))).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "POS-0001").
		AssertJSONPath("data.owner_id", party.ID.String()).
		AssertJSONPath("data.owner.name", party.Name).
		AssertJSONPath("data.payment_type", "tarjeta").
		AssertJSONPath("data.subtotal", 33613.45).
		AssertJSONPath("data.tax_total", 6386.55).
		AssertJSONPath("data.total", 40000).
		AssertJSONCount("data.payments", 1).
		AssertJSONPath("data.payments.0.method", "tarjeta").
		AssertJSONPath("data.payments.0.reference", "AUTH-1").
		AssertJSONPath("data.payments.0.received", nil)

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(8),
	})
}

// La venta sin cliente registrado queda al consumidor final y guarda el serial de la transferencia
func TestWalkInSalesWithTransfers(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", walkInSalePayload(product.ID.String(), 1, transferPayment(20000, "TRF-1"))).
		AssertCreated().
		AssertJSONPath("data.owner.name", "CONSUMIDOR FINAL").
		AssertJSONPath("data.owner.document_number", "222222222222").
		AssertJSONPath("data.payment_type", "transferencia").
		AssertJSONPath("data.total", 20000).
		AssertJSONCount("data.payments", 1).
		AssertJSONPath("data.payments.0.reference", "TRF-1")
}

// Se pueden combinar efectivo y transferencia en la misma venta
func TestSalesAcceptMixedPayments(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)

	payload := directSalePayload(
		party.ID.String(),
		product.ID.String(),
		1,
		cashPayment(10000, 20000),
		transferPayment(20000, "TRF-2"),
	)

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertCreated().
		AssertJSONPath("data.payment_type", "mixto").
		AssertJSONPath("data.total", 30000).
		AssertJSONCount("data.payments", 2).
		AssertJSONPath("data.payments.0.amount", 10000).
		AssertJSONPath("data.payments.0.change", 10000).
		AssertJSONPath("data.payments.1.method", "transferencia").
		AssertJSONPath("data.payments.1.reference", "TRF-2")
}

// Una consulta solo puede tener una venta
func TestConsultationsCanOnlyHaveOneSale(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, profile, product, numeric.MustParse("1.00"))
	payload := consultationSalePayload(consultation.ID.String(), cashPayment(30000, 30000))

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertCreated()

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertConflict().
		AssertJSONPath("message", "La consulta ya tiene una venta")
}

// Un veterinario no puede vender la consulta de otro
func TestVetsCannotSellOtherVetsConsultations(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	other := client.Create(factories.Veterinarian)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, other, product, numeric.MustParse("1.00"))

	client.WithToken(token).
		PostJSON("/api/v1/sales", consultationSalePayload(consultation.ID.String(), cashPayment(30000, 30000))).
		AssertForbidden().
		AssertJSONPath("message", "Solo puedes emitir la venta de tus consultas")
}

// El admin puede vender cualquier consulta
func TestAdminsCanSellAnyConsultation(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)
	pet := client.Create(factories.Pet)
	veterinarian := client.Create(factories.Veterinarian)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, veterinarian, product, numeric.MustParse("1.00"))

	client.WithToken(token).
		PostJSON("/api/v1/sales", consultationSalePayload(consultation.ID.String(), cashPayment(30000, 30000))).
		AssertCreated()
}

// El propietario no emite ventas
func TestOwnersCannotCreateSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// La venta necesita pagos
func TestSalesRequirePayments(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", map[string]any{
			"owner_id": party.ID.String(),
			"items":    []any{directSaleItem(product.ID.String(), 1, 0)},
			"payments": []any{},
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "Agrega al menos un pago")
}

// Los pagos deben sumar el total de la venta
func TestSalesRejectPaymentsThatDoNotMatchTheTotal(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(10000, 10000))).
		AssertUnprocessable().
		AssertJSONPath("message", "La suma de los pagos debe ser igual al total de la venta")
}

// El efectivo recibido debe cubrir el monto del pago
func TestSalesRejectInsufficientCash(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 10000))).
		AssertUnprocessable().
		AssertJSONPath("message", "El efectivo recibido debe ser mayor o igual al monto del pago")
}

// La transferencia exige serial
func TestSalesRejectTransfersWithoutReference(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, transferPayment(20000, ""))).
		AssertUnprocessable().
		AssertJSONPath("message", "El serial de la transferencia es obligatorio")
}

// El descuento no puede superar la linea
func TestSalesRejectInvalidDiscounts(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))
	payload["items"] = []any{directSaleItem(product.ID.String(), 1, 30000)}

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El descuento no puede ser mayor que el valor de la línea")
}

// Un producto sin precio de venta responde 422
func TestSalesRejectProductsWithoutPrice(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := client.Create(factories.Product, func(product *models.Product) {
		product.TrackStock = true
		product.SalePrice = nil
	})

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))).
		AssertUnprocessable().
		AssertJSONPath("message", "El producto no tiene precio de venta")
}

// Sin stock la venta directa responde 409
func TestSalesRejectInsufficientStock(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 1, 20000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 2, cashPayment(40000, 40000))).
		AssertConflict().
		AssertJSONPath("message", "No hay stock suficiente para el producto "+product.Name)

	client.AssertDatabaseCount("sales", 0)
	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(1),
	})
}

// La venta de consulta no lleva items
func TestConsultationSalesRejectItems(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, profile, product, numeric.MustParse("1.00"))

	client.WithToken(token).
		PostJSON("/api/v1/sales", map[string]any{
			"consultation_id": consultation.ID.String(),
			"items":           []any{directSaleItem(product.ID.String(), 1, 0)},
			"payments":        []any{cashPayment(30000, 30000)},
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "La venta de una consulta no lleva cliente ni items")
}

// Los consecutivos de venta son seguidos
func TestSalesUseConsecutiveNumbers(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)
	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "POS-0001")

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "POS-0002")
}

// El descuento se calcula con IVA incluido
func TestSalesCalculateDiscountsWithTax(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 10000, models.TaxGravado, 19)

	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(9000, 9000))
	payload["items"] = []any{directSaleItem(product.ID.String(), 1, 1000)}

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertCreated().
		AssertJSONPath("data.discount_total", 1000).
		AssertJSONPath("data.subtotal", 7563.03).
		AssertJSONPath("data.tax_total", 1436.97).
		AssertJSONPath("data.total", 9000).
		AssertJSONPath("data.items.0.discount", 1000).
		AssertJSONPath("data.items.0.discount_rate", "10.00")
}

// Sin token no se puede vender
func TestSalesStoreRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)

	client.PostJSON("/api/v1/sales", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}

// Con la facturacion electronica apagada la venta electronica responde 422
func TestElectronicSalesRequireTheClinicSetting(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))
	payload["is_electronic"] = true

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La clínica no tiene habilitada la facturación electrónica")
}

// Con la facturacion habilitada la venta electronica usa su propia secuencia y prefijo
func TestElectronicSalesUseTheElectronicSequence(t *testing.T) {
	client := tests.New(t)
	electronicClinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))
	payload["is_electronic"] = true

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "FE-0001").
		AssertJSONPath("data.is_electronic", true).
		AssertJSONPath("data.electronic_status", "no_enviada").
		AssertJSONPath("data.reference_code", "FE-0001")

	// La siguiente venta del POS no gasta el consecutivo electronico
	posPayload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))
	client.WithToken(token).
		PostJSON("/api/v1/sales", posPayload).
		AssertCreated().
		AssertJSONPath("data.consecutive_number", "POS-0001")
}

// Si la clinica no es responsable de IVA la venta no despeja impuestos
func TestSalesUseClinicVatResponsibility(t *testing.T) {
	client := tests.New(t)
	resetSaleSequences(t, client)
	client.Create(factories.ThirdParty.State(factories.ConsumidorFinal))
	client.Create(factories.ClinicSetting.State(factories.NotVatResponsible))
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)

	client.WithToken(token).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(30000, 30000))).
		AssertCreated().
		AssertJSONPath("data.subtotal", 30000).
		AssertJSONPath("data.tax_total", 0).
		AssertJSONPath("data.total", 30000).
		AssertJSONPath("data.items.0.base_total", 30000).
		AssertJSONPath("data.items.0.tax_total", 0)
}

// La fecha de vencimiento solo aplica para ventas electronicas
func TestSalesRejectDueDateWithoutElectronicMode(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	payload := directSalePayload(party.ID.String(), product.ID.String(), 1, cashPayment(20000, 20000))
	payload["due_date"] = "2027-01-31"

	client.WithToken(token).
		PostJSON("/api/v1/sales", payload).
		AssertUnprocessable()
}
