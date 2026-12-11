package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// SaleReturnItems guarda cada linea devuelta con el precio y los impuestos de la venta original
func createSaleReturnItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_return_items", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("sale_return_id").References("sale_returns").CascadeOnDelete()
		table.ForeignUUID("sale_item_id").References("sale_items").RestrictOnDelete()
		table.Decimal("quantity", 10, 2)
		table.BigInteger("unit_price")
		table.BigInteger("discount").Default(0)
		table.Decimal("discount_rate", 5, 2).Default(0)
		table.Enum("tax_type", "exento", "gravado")
		table.Integer("tax_rate")
		table.BigInteger("base_total")
		table.BigInteger("tax_total")
		table.BigInteger("total")
		table.Timestamps()

		table.Unique("sale_return_id", "sale_item_id")
		table.Index("sale_item_id")
		table.Check("sale_return_items_quantity_check", "quantity > 0")
		table.Check("sale_return_items_unit_price_check", "unit_price >= 0")
		table.Check("sale_return_items_discount_check", "discount >= 0 and discount <= quantity * unit_price")
		table.Check("sale_return_items_discount_rate_check", "discount_rate >= 0 and discount_rate <= 100")
		table.Check("sale_return_items_tax_rate_check", "tax_rate >= 0 and tax_rate <= 100")
		table.Check("sale_return_items_base_total_check", "base_total >= 0")
		table.Check("sale_return_items_tax_total_check", "tax_total >= 0")
		table.Check("sale_return_items_total_check", "total >= 0")
		table.Check("sale_return_items_total_sum_check", "total = base_total + tax_total")
	})
}
