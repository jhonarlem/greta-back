package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin ve cualquier producto
func TestAdminsCanSeeProducts(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		GetJSON("/api/v1/products/"+product.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", product.ID.String())
}

// El veterinario tambien ve el detalle
func TestVetsCanSeeProducts(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		GetJSON("/api/v1/products/" + product.ID.String()).
		AssertOK()
}

// El propietario no ve productos
func TestOwnersCannotSeeProducts(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	token := tokenForUser(t, client, &owner)
	product := client.Create(factories.Product)

	client.WithToken(token).
		GetJSON("/api/v1/products/"+product.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Un producto inexistente responde 404
func TestProductsShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/products/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver
func TestProductsShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product)

	client.GetJSON("/api/v1/products/"+product.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
