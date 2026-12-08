package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja 20 productos y servicios sin duplicar
func TestProductsSeederCreatesTheCatalog(t *testing.T) {
	client := tests.New(t)

	client.Seed("products").Seed("products")

	client.AssertDatabaseCount("products", 20)
	client.AssertDatabaseHas("products", db.Values{
		"sku":  "ALIMENTO-ADULTO-15",
		"kind": "producto",
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":  "CONSULTA-GENERAL",
		"kind": "servicio",
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":  "EXAMEN-LABORATORIO",
		"kind": "servicio",
	})
}

// El seeder deja un producto con stock bajo para probar el aviso
func TestProductsSeederLeavesLowStockItems(t *testing.T) {
	client := tests.New(t)
	client.Seed("products")

	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/products?low_stock=true").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.sku", "AMOXICILINA")
}
