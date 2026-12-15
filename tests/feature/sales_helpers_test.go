package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

// resetSaleSequences vuelve las secuencias de consecutivos a uno
// El truncate de las pruebas no reinicia las secuencias
func resetSaleSequences(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	for _, sequence := range []string{"pos_sale_consecutive_seq", "electronic_sale_consecutive_seq", "sale_return_consecutive_seq"} {
		if _, err := db.Exec(client.Context(), "alter sequence "+sequence+" restart with 1"); err != nil {
			t.Fatalf("no se pudo reiniciar la secuencia %s: %v", sequence, err)
		}
	}
}

// clinicSettings deja lista la configuracion singleton que necesitan las ventas
// Tambien deja el CONSUMIDOR FINAL para las ventas sin cliente registrado
func clinicSettings(t *testing.T, client *laraveltest.Client) models.ClinicSetting {
	t.Helper()

	resetSaleSequences(t, client)

	client.Create(factories.ThirdParty.State(factories.ConsumidorFinal))

	return client.Create(factories.ClinicSetting)
}

// electronicClinicSettings deja la configuracion con Factus habilitado
func electronicClinicSettings(t *testing.T, client *laraveltest.Client) models.ClinicSetting {
	t.Helper()

	resetSaleSequences(t, client)

	client.Create(factories.ThirdParty.State(factories.ConsumidorFinal))

	return client.Create(factories.ClinicSetting.State(factories.ElectronicClinicSetting))
}

func saleProduct(
	t *testing.T,
	client *laraveltest.Client,
	stock int64,
	salePrice int64,
	taxType models.TaxType,
	taxRate int,
) models.Product {
	t.Helper()

	return client.Create(factories.Product, func(product *models.Product) {
		price := salePrice
		cost := salePrice / 2
		product.CurrentStock = numeric.FromInt(stock)
		product.MinimumStock = numeric.FromInt(0)
		product.TrackStock = true
		product.PurchasePrice = &cost
		product.SalePrice = &price
		product.TaxType = taxType
		product.TaxRate = taxRate
	})
}

func createSaleConsultation(
	t *testing.T,
	client *laraveltest.Client,
	pet models.Pet,
	veterinarian models.Veterinarian,
	product models.Product,
	quantity numeric.Decimal,
) models.Consultation {
	t.Helper()

	consultation := client.Create(
		factories.Consultation.For("pet", pet).For("veterinarian", veterinarian),
	)

	unitPrice := int64(0)
	if product.SalePrice != nil {
		unitPrice = *product.SalePrice
	}

	line := models.ConsultationProduct{
		ConsultationID: consultation.ID,
		ProductID:      product.ID,
		Quantity:       quantity,
		UnitPrice:      unitPrice,
	}
	if err := model.Create(client.Context(), &line); err != nil {
		t.Fatalf("no se pudo crear la linea de la consulta: %v", err)
	}

	return consultation
}

func cashPayment(amount, received int64) map[string]any {
	return map[string]any{
		"method":   "efectivo",
		"amount":   amount,
		"received": received,
	}
}

func transferPayment(amount int64, reference string) map[string]any {
	return map[string]any{
		"method":    "transferencia",
		"amount":    amount,
		"reference": reference,
	}
}

func cardPayment(amount int64, reference string) map[string]any {
	return map[string]any{
		"method":    "tarjeta",
		"amount":    amount,
		"reference": reference,
	}
}

func consultationSalePayload(consultationID string, payments ...map[string]any) map[string]any {
	list := make([]any, 0, len(payments))
	for _, payment := range payments {
		list = append(list, payment)
	}

	return map[string]any{
		"consultation_id": consultationID,
		"payments":        list,
	}
}

func directSaleItem(productID string, quantity float64, discount int64) map[string]any {
	return map[string]any{
		"product_id": productID,
		"quantity":   quantity,
		"discount":   discount,
	}
}

func directSalePayload(ownerID, productID string, quantity float64, payments ...map[string]any) map[string]any {
	list := make([]any, 0, len(payments))
	for _, payment := range payments {
		list = append(list, payment)
	}

	return map[string]any{
		"owner_id": ownerID,
		"items":    []any{directSaleItem(productID, quantity, 0)},
		"payments": list,
	}
}

// Sin owner_id la venta queda al CONSUMIDOR FINAL del seeder
func walkInSalePayload(productID string, quantity float64, payments ...map[string]any) map[string]any {
	list := make([]any, 0, len(payments))
	for _, payment := range payments {
		list = append(list, payment)
	}

	return map[string]any{
		"items":    []any{directSaleItem(productID, quantity, 0)},
		"payments": list,
	}
}
