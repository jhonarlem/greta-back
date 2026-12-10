package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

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

func walkInSalePayload(customerName, productID string, quantity float64, payments ...map[string]any) map[string]any {
	list := make([]any, 0, len(payments))
	for _, payment := range payments {
		list = append(list, payment)
	}

	return map[string]any{
		"customer_name":            customerName,
		"customer_document_type":   "CC",
		"customer_document_number": "1020304051",
		"customer_email":           "ocasional@example.com",
		"items":                    []any{directSaleItem(productID, quantity, 0)},
		"payments":                 list,
	}
}
