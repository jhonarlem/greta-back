package feature_test

import "go.laravel.com/numeric"

func decimalPtr(value string) *numeric.Decimal {
	decimal := numeric.MustParse(value)
	return &decimal
}

func consultationPayload(petID string) map[string]any {
	return map[string]any{
		"pet_id":           petID,
		"consulted_at":     "2026-12-15T10:00:00-05:00",
		"weight_kg":        12.5,
		"temperature_c":    38.5,
		"heart_rate":       90,
		"respiratory_rate": 20,
		"reason":           "control general",
		"symptoms":         "sin sintomas",
		"diagnosis":        "paciente sano",
		"treatment":        "ninguno",
		"observations":     "todo bien",
		"products":         []any{},
	}
}

func consultationLine(productID string, quantity float64, route string) map[string]any {
	line := map[string]any{
		"product_id": productID,
		"quantity":   quantity,
	}
	if route != "" {
		line["administration_route"] = route
	}

	return line
}
