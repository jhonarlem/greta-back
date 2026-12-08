package feature_test

func productPayload(sku string) map[string]any {
	return map[string]any{
		"sku":            sku,
		"name":           "alimento adulto",
		"description":    "concentrado para perro",
		"kind":           "producto",
		"category":       "alimento",
		"unit":           "bolsa",
		"purchase_price": 95000,
		"sale_price":     125000,
		"tax_type":       "gravado",
		"tax_rate":       19,
		"track_stock":    true,
		"current_stock":  12,
		"minimum_stock":  3,
	}
}

func servicePayload(sku string) map[string]any {
	return map[string]any{
		"sku":         sku,
		"name":        "consulta general",
		"kind":        "servicio",
		"category":    "consulta",
		"unit":        "sesion",
		"sale_price":  50000,
		"tax_type":    "exento",
		"tax_rate":    0,
		"track_stock": false,
	}
}
