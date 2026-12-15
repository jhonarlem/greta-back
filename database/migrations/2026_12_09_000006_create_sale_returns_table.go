package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// SaleReturns guarda el documento de una devolucion parcial o total
// No modifica la venta original y el reembolso siempre es en efectivo
// Las notas credito electronicas quedan listas para Factus v2
func createSaleReturnsTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_returns", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("consecutive_number").Unique()
		table.String("reference_code").Nullable().Unique()
		table.ForeignUUID("sale_id").References("sales").RestrictOnDelete()
		table.Text("reason")
		table.BigInteger("refund_subtotal")
		table.BigInteger("refund_discount_total").Default(0)
		table.BigInteger("refund_tax_total")
		table.BigInteger("refund_total")
		table.Boolean("is_electronic").Default(false)
		table.Enum("electronic_status", "no_aplica", "no_enviada", "pendiente", "enviada", "aceptada", "rechazada", "anulada").Default("no_aplica")
		table.Integer("correction_concept_code").Default(1)
		table.Integer("customization_id").Default(20)
		table.String("bill_number").Nullable()
		table.String("electronic_number").Nullable()
		table.String("cufe").Nullable()
		table.Text("qr_code_value").Nullable()
		table.Text("public_url").Nullable()
		table.Text("electronic_error").Nullable()
		table.Integer("electronic_attempts").Default(0)
		table.Timestamp("electronic_sent_at").Nullable()
		table.Timestamp("electronic_accepted_at").Nullable()
		table.JSONB("electronic_request").Nullable()
		table.JSONB("electronic_response").Nullable()
		table.ForeignUUID("processed_by_user_id").References("users").RestrictOnDelete()
		table.Timestamps()

		table.Index("sale_id")
		table.Index("processed_by_user_id")
		table.Index("electronic_status")
		table.Check("sale_returns_refund_subtotal_check", "refund_subtotal >= 0")
		table.Check("sale_returns_refund_discount_total_check", "refund_discount_total >= 0")
		table.Check("sale_returns_refund_tax_total_check", "refund_tax_total >= 0")
		table.Check("sale_returns_refund_total_check", "refund_total >= 0")
		table.Check("sale_returns_refund_total_sum_check", "refund_total = refund_subtotal + refund_tax_total")
		table.Check("sale_returns_correction_concept_code_check", "correction_concept_code in (1, 2)")
		table.Check("sale_returns_customization_id_check", "customization_id > 0")
		table.Check("sale_returns_electronic_attempts_check", "electronic_attempts >= 0")
		table.Check("sale_returns_electronic_mode_check", "is_electronic or electronic_status = 'no_aplica'")
		table.Check("sale_returns_electronic_reference_check", "not is_electronic or reference_code is not null")
	})
}
