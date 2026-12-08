package feature_test

import (
	"testing"

	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// El admin lista productos y servicios
func TestAdminsCanListProducts(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.Create(factories.Product)
	client.Create(factories.Product.State(factories.ServiceProduct))

	client.WithToken(token).
		GetJSON("/api/v1/products").
		AssertOK().
		AssertJSONCount("data", 2)
}

// El veterinario tambien puede ver el catalogo
func TestVetsCanListProducts(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	client.Create(factories.Product)

	client.WithToken(token).
		GetJSON("/api/v1/products").
		AssertOK().
		AssertJSONCount("data", 1)
}

// El propietario no puede listar productos
func TestOwnersCannotListProducts(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	token := tokenForUser(t, client, &owner)

	client.WithToken(token).
		GetJSON("/api/v1/products").
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El listado se puede filtrar por tipo
func TestProductsCanBeFilteredByKind(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	client.Create(factories.Product)
	client.Create(factories.Product.State(factories.ServiceProduct))

	client.WithToken(token).
		GetJSON("/api/v1/products?kind=servicio").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.kind", "servicio")
}

// El listado se puede buscar por nombre SKU o descripcion
func TestProductsCanBeSearched(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	client.Create(factories.Product, func(product *models.Product) {
		product.Name = "ALIMENTO ADULTO"
	})
	client.Create(factories.Product, func(product *models.Product) {
		product.Name = "JUGUETE"
	})

	client.WithToken(token).
		GetJSON("/api/v1/products?search=alimento").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.name", "ALIMENTO ADULTO")
}

// El listado puede traer solo los que estan en stock bajo
func TestProductsCanBeFilteredByLowStock(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	client.Create(factories.Product, func(product *models.Product) {
		product.CurrentStock = numeric.FromInt(10)
	})
	client.Create(factories.Product.State(factories.LowStockProduct))

	client.WithToken(token).
		GetJSON("/api/v1/products?low_stock=true").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.is_low_stock", true)
}

// Un filtro desconocido responde en español
func TestProductsRejectUnknownFilters(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/products?kind=otro").
		AssertUnprocessable().
		AssertJSONPath("message", "El tipo debe ser producto o servicio")

	client.WithToken(token).
		GetJSON("/api/v1/products?category=xxx").
		AssertUnprocessable().
		AssertJSONPath("message", "La categoría no es válida")
}

// Sin token no se puede listar
func TestProductsRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/products").
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
