package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Sales guarda la venta de una consulta o de mostrador
// El cliente vive en third_parties y se congela en customer_snapshot al emitir
// El modo es hibrido: POS interno o factura electronica via Factus v2
func createSalesTable(ctx context.Context) error {
	return schema.Create(ctx, "sales", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("consecutive_number").Unique()
		table.ForeignUUID("consultation_id").Nullable().Unique().References("consultations").RestrictOnDelete()
		table.ForeignUUID("owner_id").References("third_parties").RestrictOnDelete()
		table.ForeignUUID("issued_by_user_id").References("users").RestrictOnDelete()
		table.Boolean("is_electronic").Default(false)
		table.Enum("electronic_status", "no_aplica", "no_enviada", "pendiente", "enviada", "aceptada", "rechazada", "anulada").Default("no_aplica")
		table.String("reference_code").Nullable().Unique()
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
		table.Date("due_date").Nullable()
		table.Enum("status", "pagado", "anulado").Default("pagado")
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("discount_total").Default(0)
		table.BigInteger("tax_total").Default(0)
		table.BigInteger("total").Default(0)
		table.JSONB("customer_snapshot").Nullable()
		table.ForeignUUID("voided_by_user_id").Nullable().References("users").RestrictOnDelete()
		table.Text("void_reason").Nullable()
		table.Timestamp("voided_at").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("owner_id", "created_at")
		table.Index("status", "created_at")
		table.Index("electronic_status")
		table.Check("sales_subtotal_check", "subtotal >= 0")
		table.Check("sales_discount_total_check", "discount_total >= 0")
		table.Check("sales_tax_total_check", "tax_total >= 0")
		table.Check("sales_total_check", "total >= 0")
		table.Check("sales_total_sum_check", "total = subtotal + tax_total")
		table.Check("sales_electronic_attempts_check", "electronic_attempts >= 0")
		table.Check("sales_electronic_mode_check", "is_electronic or electronic_status = 'no_aplica'")
		table.Check("sales_electronic_reference_check", "not is_electronic or reference_code is not null")
	})
}
