package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// Los seeders guardan los textos libres en mayusculas
// Los correos y los enums se quedan en minuscula
func TestSeedersKeepFreeTextUppercase(t *testing.T) {
	client := tests.New(t)

	client.Seed("medical_history")
	client.Seed("preventive_treatments")
	client.Seed("sales")

	check := func(table string, columns ...string) {
		t.Helper()

		for _, column := range columns {
			count, err := db.Table(table).
				WhereRaw(fmt.Sprintf("%s ~ '[a-z]'", column)).
				Count(client.Context())
			if err != nil {
				t.Fatalf("no se pudo revisar %s.%s: %v", table, column, err)
			}
			if count > 0 {
				t.Errorf("%s.%s tiene %d filas con minusculas", table, column, count)
			}
		}
	}

	check("users", "name")
	check("third_parties", "name", "company", "street", "organization_type", "tribute", "fiscal_responsibilities")
	check("pets", "name", "breed", "color")
	check("veterinarians", "professional_card", "specialty")
	check("appointments", "reason")
	check("products", "sku", "name", "description")
	check("consultations", "reason", "symptoms", "diagnosis", "treatment", "observations")
	check("consultation_products", "administration_route")
	check("preventive_treatments", "biological_name", "laboratory", "lot", "administered_dose", "notes")
	check("sales", "consecutive_number", "customer_name", "customer_document_type", "customer_address", "customer_legal_organization", "customer_tribute", "reference_code", "void_reason")
	check("sale_items", "sku", "description")
	check("sale_payments", "reference")
}
