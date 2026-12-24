package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// El admin crea un producto y el texto queda normalizado
func TestAdminsCanCreateProducts(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		PostJSON("/api/v1/products", productPayload("ali-001")).
		AssertCreated().
		AssertJSONPath("data.sku", "ALI-001").
		AssertJSONPath("data.name", "ALIMENTO ADULTO").
		AssertJSONPath("data.description", "CONCENTRADO PARA PERRO").
		AssertJSONPath("data.kind", "producto").
		AssertJSONPath("data.track_stock", true).
		AssertJSONPath("data.is_low_stock", false).
		AssertJSONPath("data.is_active", true)
}

// El admin crea un servicio no inventariable
func TestAdminsCanCreateServices(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		PostJSON("/api/v1/products", servicePayload("cons-001")).
		AssertCreated().
		AssertJSONPath("data.kind", "servicio").
		AssertJSONPath("data.track_stock", false).
		AssertJSONPath("data.is_low_stock", false)
}

// Solo el admin crea productos
func TestOnlyAdminsCanCreateProducts(t *testing.T) {
	client := tests.New(t)
	vetTok := vetToken(t, client)
	owner := client.Create(factories.User)
	ownerTok := tokenForUser(t, client, &owner)

	client.WithToken(vetTok).
		PostJSON("/api/v1/products", productPayload("vet-001")).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")

	client.WithToken(ownerTok).
		PostJSON("/api/v1/products", productPayload("own-001")).
		AssertForbidden().
		AssertJSONPath("message", "No autorizado")
}

// El SKU no se puede repetir
func TestProductsRejectDuplicateSKU(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	client.WithToken(token).
		PostJSON("/api/v1/products", productPayload("ali-001")).
		AssertCreated()

	client.WithToken(token).
		PostJSON("/api/v1/products", productPayload("ali-001")).
		AssertUnprocessable().
		AssertJSONPath("message", "El código de barras ya está registrado")
}

// Un producto necesita precio de compra
func TestProductsRequirePurchasePrice(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := productPayload("ali-001")
	delete(payload, "purchase_price")

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El precio de compra es obligatorio para productos")
}

// Un servicio no lleva inventario
func TestServicesCannotTrackStock(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := servicePayload("cons-001")
	payload["track_stock"] = true

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "Los servicios no llevan inventario")
}

// Un servicio no tiene precio de compra
func TestServicesCannotHavePurchasePrice(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := servicePayload("cons-001")
	payload["purchase_price"] = 10000

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El precio de compra no aplica para servicios")
}

// Un servicio necesita precio de venta
func TestServicesRequireSalePrice(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := servicePayload("cons-001")
	delete(payload, "sale_price")

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El precio de venta es obligatorio para servicios")
}

// Un producto exento debe tener IVA 0
func TestExemptProductsMustHaveZeroTax(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := productPayload("ali-001")
	payload["tax_type"] = "exento"
	payload["tax_rate"] = 19

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "Un producto exento o excluido debe tener IVA 0")
}

// Un producto excluido se registra con IVA 0 para medicamentos veterinarios
func TestExcludedProductsAreAcceptedWithZeroTax(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := productPayload("med-001")
	payload["tax_type"] = "excluido"
	payload["tax_rate"] = 0

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertCreated().
		AssertJSONPath("data.tax_type", "excluido").
		AssertJSONPath("data.tax_rate", 0)
}

// La tarifa de IVA no puede pasar de 100
func TestProductsRejectInvalidTaxRate(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := productPayload("ali-001")
	payload["tax_rate"] = 101

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La tarifa de IVA debe estar entre 0 y 100")
}

// Los precios no pueden ser negativos
func TestProductsRejectNegativePrices(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)
	payload := productPayload("ali-001")
	payload["purchase_price"] = -1

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El precio no puede ser negativo")
}

// Un tipo o categoria desconocidos responden en español
func TestProductsRejectInvalidEnums(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	payload := productPayload("ali-001")
	payload["kind"] = "bebida"

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "El tipo debe ser producto o servicio")

	payload = productPayload("ali-002")
	payload["category"] = "bebida"

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertUnprocessable().
		AssertJSONPath("message", "La categoría no es válida")
}

// Sin token no se puede crear
func TestProductsStoreRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/products", map[string]any{}).
		AssertUnauthorized().
		AssertJSONPath("message", "No autenticado")
}

// Los precios aceptan centavos y rechazan mas de dos decimales
func TestProductsAcceptDecimalPrices(t *testing.T) {
	client := tests.New(t)
	token := adminToken(t, client)

	payload := productPayload("dec-001")
	payload["purchase_price"] = 95000.5
	payload["sale_price"] = 125000.75

	client.WithToken(token).
		PostJSON("/api/v1/products", payload).
		AssertCreated().
		AssertJSONPath("data.purchase_price", 95000.5).
		AssertJSONPath("data.sale_price", 125000.75)

	invalid := productPayload("dec-002")
	invalid["sale_price"] = 125000.755

	client.WithToken(token).
		PostJSON("/api/v1/products", invalid).
		AssertUnprocessable().
		AssertJSONPath("message", "El precio solo puede tener dos decimales")
}
