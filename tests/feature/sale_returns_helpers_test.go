package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

func saleReturnLine(saleItemID string, quantity float64) map[string]any {
	return map[string]any{
		"sale_item_id": saleItemID,
		"quantity":     quantity,
	}
}

func saleReturnPayload(reason string, lines ...map[string]any) map[string]any {
	list := make([]any, 0, len(lines))
	for _, line := range lines {
		list = append(list, line)
	}

	return map[string]any{
		"reason": reason,
		"items":  list,
	}
}

func latestSale(t *testing.T, client *laraveltest.Client) models.Sale {
	t.Helper()

	sale, err := model.Query[models.Sale]().
		With("items").
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatalf("no se encontró la venta: %v", err)
	}

	return sale
}
