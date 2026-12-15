package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// SaleReturnItems guarda cada linea devuelta con sus totales
// El precio el descuento y los impuestos quedan congelados en la linea original de sale_items
func createSaleReturnItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_return_items", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("sale_return_id").References("sale_returns").RestrictOnDelete()
		table.ForeignUUID("sale_item_id").References("sale_items").RestrictOnDelete()
		table.Decimal("quantity", 10, 2)
		table.BigInteger("base_total")
		table.BigInteger("tax_total")
		table.BigInteger("total")
		table.Timestamps()

		table.Unique("sale_return_id", "sale_item_id")
		table.Index("sale_item_id")
		table.Check("sale_return_items_quantity_check", "quantity > 0")
		table.Check("sale_return_items_base_total_check", "base_total >= 0")
		table.Check("sale_return_items_tax_total_check", "tax_total >= 0")
		table.Check("sale_return_items_total_check", "total >= 0")
		table.Check("sale_return_items_total_sum_check", "total = base_total + tax_total")
	})
}
