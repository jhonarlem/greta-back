package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// SaleItems guarda las lineas con precio costo impuestos y descuento congelados
func createSaleItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_items", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("sale_id").References("sales").CascadeOnDelete()
		table.Enum("type", "producto", "servicio")
		table.ForeignUUID("product_id").Nullable().References("products").RestrictOnDelete()
		table.String("sku").Nullable()
		table.String("description")
		table.Decimal("quantity", 10, 2)
		table.BigInteger("unit_price")
		table.BigInteger("unit_cost").Nullable()
		table.BigInteger("discount").Default(0)
		table.Decimal("discount_rate", 5, 2).Default(0)
		table.Enum("tax_type", "exento", "gravado")
		table.Integer("tax_rate")
		table.BigInteger("base_total")
		table.BigInteger("tax_total")
		table.BigInteger("total")
		table.Timestamps()

		table.Index("sale_id")
		table.Index("product_id")
		table.Check("sale_items_quantity_check", "quantity > 0")
		table.Check("sale_items_unit_price_check", "unit_price >= 0")
		table.Check("sale_items_unit_cost_check", "unit_cost is null or unit_cost >= 0")
		table.Check("sale_items_discount_check", "discount >= 0 and discount <= quantity * unit_price")
		table.Check("sale_items_discount_rate_check", "discount_rate >= 0 and discount_rate <= 100")
		table.Check("sale_items_tax_rate_check", "tax_rate >= 0 and tax_rate <= 100")
		table.Check("sale_items_base_total_check", "base_total >= 0")
		table.Check("sale_items_tax_total_check", "tax_total >= 0")
		table.Check("sale_items_total_check", "total >= 0")
		table.Check("sale_items_total_sum_check", "total = base_total + tax_total")
	})
}
