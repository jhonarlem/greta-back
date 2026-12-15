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

// La anulación de una venta directa devuelve el stock
func TestVoidingDirectSalesRestoresStock(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, _ := vetWithProfile(t, client)
	_, _, party := ownerUser(t, client)
	product := saleProduct(t, client, 10, 20000, models.TaxGravado, 19)

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", directSalePayload(party.ID.String(), product.ID.String(), 2, cashPayment(40000, 40000))).
		AssertCreated()

	sale, err := model.Query[models.Sale]().WhereEq("consecutive_number", "POS-0001").First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la venta: %v", err)
	}

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(8),
	})

	admin := adminToken(t, client)

	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "error de cobro"}).
		AssertOK().
		AssertJSONPath("data.status", "anulado").
		AssertJSONPath("data.void_reason", "ERROR DE COBRO")

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(10),
	})

	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "otra vez"}).
		AssertConflict().
		AssertJSONPath("message", "La venta ya está anulada")
}

// La anulación de una venta de consulta no toca el stock clínico
func TestVoidingConsultationSalesKeepsStock(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, vetToken, profile := vetWithProfile(t, client)
	pet := client.Create(factories.Pet)
	product := saleProduct(t, client, 10, 30000, models.TaxGravado, 19)
	consultation := createSaleConsultation(t, client, pet, profile, product, numeric.MustParse("1.00"))

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales", consultationSalePayload(consultation.ID.String(), cashPayment(30000, 30000))).
		AssertCreated()

	sale, err := model.Query[models.Sale]().WhereEq("consecutive_number", "POS-0001").First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la venta: %v", err)
	}

	admin := adminToken(t, client)

	client.WithToken(admin).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "prueba"}).
		AssertOK().
		AssertJSONPath("data.status", "anulado")

	client.AssertDatabaseHas("products", db.Values{
		"id":            product.ID,
		"current_stock": numeric.FromInt(10),
	})
}

// El veterinario no puede anular
func TestVetsCannotVoidSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	user, vetToken, _ := vetWithProfile(t, client)
	sale := client.Create(factories.Sale.For("issued_by_user", *user))

	client.WithToken(vetToken).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "prueba"}).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El propietario no puede anular
func TestOwnersCannotVoidSales(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	_, token, party := ownerUser(t, client)
	sale := client.Create(factories.Sale.For("owner", party))

	client.WithToken(token).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "prueba"}).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El motivo es obligatorio
func TestVoidingSalesRequiresAReason(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	token := adminToken(t, client)
	sale := client.Create(factories.Sale)

	client.WithToken(token).
		PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{}).
		AssertUnprocessable().
		AssertJSONPath("message", "El campo motivo es obligatorio")
}

// Sin token no se puede anular
func TestVoidingSalesRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	clinicSettings(t, client)
	sale := client.Create(factories.Sale)

	client.PostJSON("/api/v1/sales/"+sale.ID.String()+"/void", map[string]any{"reason": "prueba"}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
