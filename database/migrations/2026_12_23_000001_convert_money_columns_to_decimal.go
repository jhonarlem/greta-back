package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Convierte los campos monetarios a DECIMAL(14,2) para guardar precios con centavos.
func convertMoneyColumnsToDecimal(ctx context.Context) error {
	changes := []struct {
		table  string
		define func(table *schema.Blueprint)
	}{
		{
			table: "products",
			define: func(table *schema.Blueprint) {
				table.Decimal("purchase_price", 14, 2).Nullable().Change()
				table.Decimal("sale_price", 14, 2).Nullable().Change()
			},
		},
		{
			table: "sales",
			define: func(table *schema.Blueprint) {
				table.Decimal("subtotal", 14, 2).Default(0).Change()
				table.Decimal("discount_total", 14, 2).Default(0).Change()
				table.Decimal("tax_total", 14, 2).Default(0).Change()
				table.Decimal("total", 14, 2).Default(0).Change()
			},
		},
		{
			table: "sale_items",
			define: func(table *schema.Blueprint) {
				table.Decimal("unit_price", 14, 2).Change()
				table.Decimal("unit_cost", 14, 2).Nullable().Change()
				table.Decimal("discount", 14, 2).Default(0).Change()
				table.Decimal("base_total", 14, 2).Change()
				table.Decimal("tax_total", 14, 2).Change()
				table.Decimal("total", 14, 2).Change()
			},
		},
		{
			table: "sale_payments",
			define: func(table *schema.Blueprint) {
				table.Decimal("amount", 14, 2).Change()
				table.Decimal("received", 14, 2).Nullable().Change()
				table.Decimal("change", 14, 2).Nullable().Change()
			},
		},
		{
			table: "sale_returns",
			define: func(table *schema.Blueprint) {
				table.Decimal("refund_subtotal", 14, 2).Change()
				table.Decimal("refund_discount_total", 14, 2).Default(0).Change()
				table.Decimal("refund_tax_total", 14, 2).Change()
				table.Decimal("refund_total", 14, 2).Change()
			},
		},
		{
			table: "sale_return_items",
			define: func(table *schema.Blueprint) {
				table.Decimal("base_total", 14, 2).Change()
				table.Decimal("tax_total", 14, 2).Change()
				table.Decimal("total", 14, 2).Change()
			},
		},
		{
			table: "consultation_products",
			define: func(table *schema.Blueprint) {
				table.Decimal("unit_price", 14, 2).Change()
			},
		},
	}

	for _, change := range changes {
		if err := schema.Alter(ctx, change.table, change.define); err != nil {
			return err
		}
	}

	return nil
}
