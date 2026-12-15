package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// ConsultationProducts guarda los productos usados en una consulta
// El precio se congela al momento de la atencion
func createConsultationProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "consultation_products", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("consultation_id").References("consultations").RestrictOnDelete()
		table.ForeignUUID("product_id").References("products").RestrictOnDelete()
		table.Decimal("quantity", 10, 2)
		table.BigInteger("unit_price")
		table.String("administration_route").Nullable()
		table.Timestamps()

		table.Index("consultation_id")
		table.Index("product_id")
		table.Unique("consultation_id", "product_id", "administration_route")
		table.Check("consultation_products_quantity_check", "quantity > 0")
		table.Check("consultation_products_unit_price_check", "unit_price >= 0")
	})
}
