package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/tests"
)

// El seeder deja diez ventas de ejemplo sin duplicar
func TestSalesSeederCreatesTheExamples(t *testing.T) {
	client := tests.New(t)

	client.Seed("sales").Seed("sales")

	client.AssertDatabaseCount("sales", 10)
	client.AssertDatabaseCount("sale_items", 11)
	client.AssertDatabaseCount("sale_payments", 11)
	client.AssertDatabaseCount("sale_counters", 1)

	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number":         "FACT-0001",
		"status":                     "pagado",
		"payment_type":               "efectivo",
		"subtotal":                   30000,
		"tax_total":                  0,
		"total":                      30000,
		"electronic_status":          "no_enviada",
		"customer_name":              "JUAN PEREZ",
		"customer_document_number":   "1020304050",
		"customer_municipality_code": "41001",
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "FACT-0002",
		"payment_type":       "tarjeta",
		"total":              38000,
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "FACT-0003",
		"status":             "anulado",
		"payment_type":       "transferencia",
		"total":              12000,
		"void_reason":        "PRUEBA DE ANULACION",
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "FACT-0004",
		"payment_type":       "efectivo",
		"discount_total":     5000,
		"subtotal":           100840,
		"tax_total":          19160,
		"total":              120000,
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number":         "FACT-0006",
		"payment_type":               "tarjeta",
		"total":                      35000,
		"customer_name":              "CONSUMIDOR FINAL",
		"customer_document_number":   "222222222222",
		"customer_municipality_code": "41676",
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "FACT-0007",
		"payment_type":       "mixto",
		"total":              44000,
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "FACT-0010",
		"payment_type":       "tarjeta",
		"subtotal":           57563,
		"tax_total":          1437,
		"total":              59000,
	})

	client.AssertDatabaseHas("sale_items", db.Values{
		"sku":        "VAC-POLIVALENTE",
		"unit_price": 30000,
		"tax_type":   "exento",
		"tax_rate":   0,
		"tax_total":  0,
		"base_total": 30000,
		"total":      30000,
	})
	client.AssertDatabaseHas("sale_items", db.Values{
		"sku":           "ALIMENTO-ADULTO-15",
		"discount":      5000,
		"unit_price":    125000,
		"tax_type":      "gravado",
		"tax_rate":      19,
		"tax_total":     19160,
		"base_total":    100840,
		"discount_rate": "4.00",
		"total":         120000,
	})
	client.AssertDatabaseHas("sale_payments", db.Values{
		"method":   "efectivo",
		"amount":   30000,
		"received": 50000,
		"change":   20000,
	})
	client.AssertDatabaseHas("sale_payments", db.Values{
		"method":    "tarjeta",
		"amount":    38000,
		"reference": "AUTH-0001",
	})
	client.AssertDatabaseHas("sale_payments", db.Values{
		"method":    "transferencia",
		"amount":    12000,
		"reference": "TRF-0001",
	})
	client.AssertDatabaseHas("sale_counters", db.Values{
		"id":          1,
		"last_number": 10,
	})

	client.AssertDatabaseHas("products", db.Values{
		"sku":           "ALIMENTO-ADULTO-15",
		"current_stock": numeric.FromInt(11),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "ARENA-GATO-10",
		"current_stock": numeric.FromInt(13),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "COLLAR-ANTIPULGAS",
		"current_stock": numeric.FromInt(5),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "JUGUETE-MORDEDOR",
		"current_stock": numeric.FromInt(12),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "CORREA-ARNES",
		"current_stock": numeric.FromInt(4),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "SHAMPOO-ANTIPULGAS",
		"current_stock": numeric.FromInt(8),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "ALCOHOL-500",
		"current_stock": numeric.FromInt(29),
	})
	client.AssertDatabaseHas("products", db.Values{
		"sku":           "AMOXICILINA",
		"current_stock": numeric.FromInt(0),
	})
}
