package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin lista todas las ventas
func TestAdminsCanListSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.Create(factories.Sale)
	client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales").
		AssertOK().
		AssertJSONCount("data", 2)
}

// El veterinario solo ve las ventas que emitio
func TestVetsOnlySeeTheirSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	user, token, _ := vetWithProfile(t, client)

	client.Create(factories.Sale.For("issued_by_user", *user))
	client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.issued_by_user_id", user.ID.String())
}

// El propietario solo ve sus ventas
func TestOwnersOnlySeeTheirSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, party := ownerUser(t, client)

	client.Create(factories.Sale.For("owner", party))
	client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.owner_id", party.ID.String())
}

// El listado se puede filtrar por estado
func TestSalesCanBeFilteredByStatus(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.Create(factories.Sale)
	client.Create(factories.Sale, func(sale *models.Sale) {
		sale.Status = models.SaleAnulado
	})

	client.WithToken(token).
		GetJSON("/api/v1/sales?status=anulado").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.status", "anulado")
}

// El listado se puede filtrar por tipo de pago
// La venta guarda el cliente en owner_id y queda al consumidor final sin owner_id
func TestWalkInSalesGoToTheDefaultCustomer(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxExento, 0)

	client.WithToken(token).
		PostJSON("/api/v1/sales", walkInSalePayload(product.ID.String(), 1, cashPayment(20000, 25000))).
		AssertCreated().
		AssertJSONPath("data.owner.name", "CONSUMIDOR FINAL").
		AssertJSONPath("data.payment_type", "efectivo").
		AssertJSONPath("data.is_electronic", false).
		AssertJSONPath("data.electronic_status", "no_aplica")
}

// El listado se puede filtrar por estado electronico
func TestSalesCanBeFilteredByElectronicStatus(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.Create(factories.Sale)
	client.Create(factories.Sale, func(sale *models.Sale) {
		sale.IsElectronic = true
		sale.ElectronicStatus = models.ElectronicAceptada
		reference := "FE-ACE-0001"
		sale.ReferenceCode = &reference
	})

	client.WithToken(token).
		GetJSON("/api/v1/sales?electronic_status=aceptada").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.electronic_status", "aceptada")
}

// El listado se puede filtrar por fecha de creacion
func TestSalesCanBeFilteredByDateRange(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.TravelTo(time.Date(2026, 12, 1, 17, 0, 0, 0, time.UTC))
	client.Create(factories.Sale)

	client.TravelTo(time.Date(2026, 12, 5, 17, 0, 0, 0, time.UTC))
	newer := client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales?from=2026-12-04&to=2026-12-06").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", newer.ID.String())
}

// Un estado que no existe responde 422
func TestSalesRejectInvalidStatusFilter(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/sales?status=perdido").
		AssertUnprocessable().
		AssertJSONPath("message", "El estado de la venta no es válido")
}

// El filtro de tipo de pago ya no existe porque se deduce de los pagos
func TestSalesIgnoreUnknownFilters(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/sales?payment_type=bitcoin").
		AssertOK()
}

// Un estado electronico que no existe responde 422
func TestSalesRejectInvalidElectronicStatusFilter(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/sales?electronic_status=perdida").
		AssertUnprocessable().
		AssertJSONPath("message", "El estado electrónico no es válido")
}

// Sin token no se pueden listar
func TestSalesRequireAuthentication(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)

	client.GetJSON("/api/v1/sales").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
