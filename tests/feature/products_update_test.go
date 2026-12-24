package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin actualiza precios y stock
func TestAdminsCanUpdateProducts(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		PatchJSON("/api/v1/products/"+product.ID.String(), map[string]any{
			"sale_price":     100000,
			"current_stock":  1,
			"minimum_stock":  5,
			"description":    "precio actualizado",
			"purchase_price": 70000,
		}).
		AssertOK().
		AssertJSONPath("data.sale_price", 100000).
		AssertJSONPath("data.is_low_stock", true).
		AssertJSONPath("data.description", "PRECIO ACTUALIZADO")

	client.AssertDatabaseHas("products", db.Values{
		"id":         product.ID,
		"sale_price": 100000,
	})
}

// El veterinario no puede editar productos
func TestVetsCannotUpdateProducts(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		PatchJSON("/api/v1/products/"+product.ID.String(), map[string]any{
			"sale_price": 1,
		}).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El SKU nuevo no puede estar repetido
func TestProductsUpdateRejectsDuplicateSKU(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	first := client.Create(factories.Product, func(product *models.Product) {
		product.SKU = "SKU-UNO"
	})
	client.Create(factories.Product, func(product *models.Product) {
		product.SKU = "SKU-DOS"
	})

	client.WithToken(token).
		PatchJSON("/api/v1/products/"+first.ID.String(), map[string]any{
			"sku": "SKU-DOS",
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El código de barras ya está registrado")
}

// Un producto se puede convertir en servicio limpiando el precio de compra
func TestProductsCanBecomeServices(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		PatchJSON("/api/v1/products/"+product.ID.String(), map[string]any{
			"kind":           "servicio",
			"category":       "consulta",
			"unit":           "sesion",
			"purchase_price": nil,
			"sale_price":     50000,
			"tax_type":       "exento",
			"tax_rate":       0,
			"track_stock":    false,
		}).
		AssertOK().
		AssertJSONPath("data.kind", "servicio").
		AssertJSONPath("data.track_stock", false).
		AssertJSONPath("data.is_low_stock", false)
}

// Un servicio no puede activar inventario
func TestServicesCannotEnableStockOnUpdate(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	service := client.Create(factories.Product.State(factories.ServiceProduct))

	client.WithToken(token).
		PatchJSON("/api/v1/products/"+service.ID.String(), map[string]any{
			"track_stock": true,
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "Los servicios no llevan inventario")
}

// Convertir un producto en servicio sin limpiar la compra falla
func TestProductsCannotBecomeServicesWithPurchasePrice(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		PatchJSON("/api/v1/products/"+product.ID.String(), map[string]any{
			"kind":        "servicio",
			"category":    "consulta",
			"unit":        "sesion",
			"track_stock": false,
		}).
		AssertUnprocessable().
		AssertJSONPath("message", "El precio de compra no aplica para servicios")
}

// Un producto inexistente responde 404
func TestProductsUpdateReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		PatchJSON("/api/v1/products/00000000-0000-0000-0000-000000000000", map[string]any{
			"sale_price": 1,
		}).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}
