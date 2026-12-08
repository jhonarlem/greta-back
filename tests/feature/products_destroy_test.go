package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// El admin desactiva un producto sin borrarlo
func TestAdminsCanDeactivateProducts(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		DeleteJSON("/api/v1/products/" + product.ID.String()).
		AssertNoContent()

	client.AssertDatabaseHas("products", db.Values{
		"id":        product.ID,
		"is_active": false,
	})
}

// El veterinario no puede desactivar productos
func TestVetsCannotDeactivateProducts(t *testing.T) {
	client := tests.New(t)
	token := vetToken(t, client)
	product := client.Create(factories.Product)

	client.WithToken(token).
		DeleteJSON("/api/v1/products/"+product.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El propietario tampoco puede desactivar productos
func TestOwnersCannotDeactivateProducts(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	token := tokenForUser(t, client, &owner)
	product := client.Create(factories.Product)

	client.WithToken(token).
		DeleteJSON("/api/v1/products/"+product.ID.String()).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// Sin token no se puede desactivar
func TestProductsDestroyRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product)

	client.DeleteJSON("/api/v1/products/"+product.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
