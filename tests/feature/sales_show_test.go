package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin ve cualquier venta
func TestAdminsCanSeeSales(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	sale := client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales/"+sale.ID.String()).
		AssertOK().
		AssertJSONPath("data.id", sale.ID.String())
}

// El veterinario ve la venta que emitio
func TestVetsCanSeeTheirOwnSales(t *testing.T) {
	client := tests.New(t)
	user, token, _ := vetWithProfile(t, client)
	sale := client.Create(factories.Sale.For("issued_by_user", *user))

	client.WithToken(token).
		GetJSON("/api/v1/sales/" + sale.ID.String()).
		AssertOK()
}

// La venta de otro veterinario responde 404
func TestVetsCannotSeeOtherVetsSales(t *testing.T) {
	client := tests.New(t)
	_, token, _ := vetWithProfile(t, client)
	sale := client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales/"+sale.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// El propietario ve su venta
func TestOwnersCanSeeTheirSales(t *testing.T) {
	client := tests.New(t)
	_, token, party := ownerUser(t, client)
	sale := client.Create(factories.Sale.For("owner", party))

	client.WithToken(token).
		GetJSON("/api/v1/sales/" + sale.ID.String()).
		AssertOK()
}

// La venta de otro propietario responde 404
func TestOwnersCannotSeeOtherSales(t *testing.T) {
	client := tests.New(t)
	_, token, _ := ownerUser(t, client)
	sale := client.Create(factories.Sale)

	client.WithToken(token).
		GetJSON("/api/v1/sales/"+sale.ID.String()).
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Una venta inexistente responde 404
func TestSalesShowReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		GetJSON("/api/v1/sales/00000000-0000-0000-0000-000000000000").
		AssertNotFound().
		AssertJSONPath("message", "No encontrado")
}

// Sin token no se puede ver
func TestSalesShowRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	sale := client.Create(factories.Sale)

	client.GetJSON("/api/v1/sales/"+sale.ID.String()).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}
