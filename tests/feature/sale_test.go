package feature_test

import (
	"testing"
	"uuid"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Una venta base nace pagada con consecutivo propietario y emisor
func TestSaleFactoryCreatesARecord(t *testing.T) {
	client := tests.New(t)
	sale := client.Create(factories.Sale)

	if sale.ID == uuid.Nil() {
		t.Fatal("la venta quedo sin id")
	}
	if version := sale.ID[6] >> 4; version != 7 {
		t.Fatalf("se esperaba UUID v7 y llego la version %d", version)
	}
	if sale.ConsecutiveNumber == "" {
		t.Fatal("la venta quedo sin consecutivo")
	}
	if sale.Status != models.SalePagado {
		t.Fatalf("se esperaba estado pagado y llego %s", sale.Status)
	}
	if sale.ElectronicStatus != models.ElectronicNoAplica {
		t.Fatalf("se esperaba no_aplica y llego %s", sale.ElectronicStatus)
	}
	if sale.OwnerID == uuid.Nil() || sale.IssuedByUserID == uuid.Nil() {
		t.Fatal("la venta quedo sin propietario o sin emisor")
	}
}
