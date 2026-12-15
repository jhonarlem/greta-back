package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Products guarda lo que se vende o se usa en la clinica
// Los precios incluyen IVA y el stock es un conteo simple sin lotes
func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("sku").Unique()
		table.String("name")
		table.Text("description").Nullable()
		table.Enum("kind", "producto", "servicio")
		table.Enum(
			"category",
			"medicamento",
			"alimento",
			"accesorio",
			"higiene",
			"insumo",
			"otro",
			"consulta",
			"examen",
			"procedimiento",
			"otro_servicio",
		)
		table.Enum("unit", "unidad", "caja", "frasco", "bolsa", "kilo", "litro", "dosis", "sesion")
		table.BigInteger("purchase_price").Nullable()
		table.BigInteger("sale_price").Nullable()
		table.Enum("tax_type", "exento", "excluido", "gravado").Default("exento")
		table.Integer("tax_rate").Default(0)
		table.Boolean("track_stock").Default(false)
		table.Decimal("current_stock", 10, 2).Default(0)
		table.Decimal("minimum_stock", 10, 2).Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("kind")
		table.Index("category")
		table.Index("is_active")
		table.Check("products_tax_rate_check", "tax_rate between 0 and 100")
		table.Check("products_prices_check", "(purchase_price is null or purchase_price >= 0) and (sale_price is null or sale_price >= 0)")
		table.Check("products_stock_check", "current_stock >= 0 and minimum_stock >= 0")
	})
}
