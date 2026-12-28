package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// El seeder deja 250 productos y servicios veterinarios sin duplicar
func TestProductsSeederCreatesTheCatalog(t *testing.T) {
	client := tests.New(t)

	client.Seed("products").Seed("products")

	client.AssertDatabaseCount("products", 250)
	client.AssertDatabaseHas("products", db.Values{
		"name": "ALIMENTO ADULTO 15 KG",
		"kind": "producto",
	})
	client.AssertDatabaseHas("products", db.Values{
		"name": "CONSULTA GENERAL",
		"kind": "servicio",
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":     "ESTERILIZACION CANINA HEMBRA",
		"category": "procedimiento",
	})
	client.AssertDatabaseHas("products", db.Values{
		"name": "BAÑO Y PELUQUERIA COMPLETA",
		"kind": "servicio",
	})
	client.AssertDatabaseHas("products", db.Values{
		"name": "EXAMEN DE LABORATORIO",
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
		AssertJSONCount("data", 4)
}
