package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/tests"
)

// El seeder deja ventas base y ventas adicionales de demostracion sin duplicar
func TestSalesSeederCreatesTheExamples(t *testing.T) {
	client := tests.New(t)

	resetSaleSequences(t, client)
	client.Seed("sales").Seed("sales")

	client.AssertDatabaseCount("sales", 68)
	client.AssertDatabaseCount("sale_items", 101)
	client.AssertDatabaseCount("sale_payments", 69)

	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "POS-0001",
		"status":             "pagado",
		"subtotal":           30000,
		"tax_total":          0,
		"total":              30000,
		"is_electronic":      false,
		"electronic_status":  "no_aplica",
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "POS-0003",
		"status":             "anulado",
		"total":              12000,
		"void_reason":        "PRUEBA DE ANULACION",
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "POS-0004",
		"discount_total":     5000,
		"subtotal":           100840.34,
		"tax_total":          19159.66,
		"total":              120000,
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "FE-0001",
		"is_electronic":      true,
		"electronic_status":  "no_enviada",
		"reference_code":     "FE-0001",
		"total":              35000,
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "POS-0006",
		"total":              44000,
	})
	client.AssertDatabaseHas("sales", db.Values{
		"consecutive_number": "POS-0009",
		"subtotal":           57563.03,
		"tax_total":          1436.97,
		"total":              59000,
	})

	client.AssertDatabaseHas("sale_items", db.Values{
		"unit_price": 30000,
		"tax_type":   "exento",
		"tax_rate":   0,
		"tax_total":  0,
		"base_total": 30000,
		"total":      30000,
	})
	client.AssertDatabaseHas("sale_items", db.Values{
		"discount":      5000,
		"unit_price":    125000,
		"tax_type":      "gravado",
		"tax_rate":      19,
		"tax_total":     19159.66,
		"base_total":    100840.34,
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

	client.AssertDatabaseHas("clinic_settings", db.Values{
		"business_name": "VETERINARIA GRETA",
	})

	client.AssertDatabaseHas("products", db.Values{
		"name":          "ALIMENTO ADULTO 15 KG",
		"current_stock": numeric.FromInt(11),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "ARENA PARA GATO 10 KG",
		"current_stock": numeric.FromInt(13),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "COLLAR ANTIPULGAS",
		"current_stock": numeric.FromInt(5),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "JUGUETE MORDEDOR",
		"current_stock": numeric.FromInt(12),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "CORREA CON ARNES",
		"current_stock": numeric.FromInt(4),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "SHAMPOO ANTIPULGAS",
		"current_stock": numeric.FromInt(8),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "ALCOHOL 500 ML",
		"current_stock": numeric.FromInt(29),
	})
	client.AssertDatabaseHas("products", db.Values{
		"name":          "AMOXICILINA 250 MG",
		"current_stock": numeric.FromInt(0),
	})
}
