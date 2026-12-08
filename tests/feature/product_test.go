package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Un producto base nace activo e inventariable
func TestProductFactoryCreatesAnActiveProduct(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product)

	if product.ID == uuid.Nil() {
		t.Fatal("el producto quedo sin id")
	}
	if version := product.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if !product.IsActive {
		t.Fatal("el producto deberia estar activo")
	}
	if !product.TrackStock {
		t.Fatal("el producto deberia llevar inventario")
	}
	if product.PurchasePrice == nil || product.SalePrice == nil {
		t.Fatal("el producto deberia tener los dos precios")
	}
	if product.Kind != models.ProductKindProducto {
		t.Fatalf("se esperaba producto y llego %s", product.Kind)
	}
}

// La factory permite crear servicios no inventariables
func TestProductFactorySupportsServices(t *testing.T) {
	client := tests.New(t)
	product := client.Create(factories.Product.State(factories.ServiceProduct))

	if product.Kind != models.ProductKindServicio {
		t.Fatalf("se esperaba servicio y llego %s", product.Kind)
	}
	if product.TrackStock {
		t.Fatal("el servicio no deberia llevar inventario")
	}
	if product.PurchasePrice != nil {
		t.Fatal("el servicio no deberia tener precio de compra")
	}
	if product.SalePrice == nil {
		t.Fatal("el servicio deberia tener precio de venta")
	}
}
