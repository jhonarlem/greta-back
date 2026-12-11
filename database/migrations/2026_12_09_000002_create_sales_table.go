package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Sales guarda la venta de una consulta o de mostrador
// Deja el snapshot del cliente y los campos opcionales de la factura electronica
func createSalesTable(ctx context.Context) error {
	return schema.Create(ctx, "sales", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("consecutive_number").Unique()
		table.ForeignUUID("consultation_id").Nullable().Unique().References("consultations").RestrictOnDelete()
		table.ForeignUUID("owner_id").Nullable().References("third_parties").RestrictOnDelete()
		table.String("customer_name").Nullable()
		table.String("customer_document_type").Nullable()
		table.String("customer_document_number").Nullable()
		table.Integer("customer_dv").Nullable()
		table.String("customer_email").Nullable()
		table.String("customer_address").Nullable()
		table.String("customer_phone").Nullable()
		table.String("customer_municipality_code").Nullable()
		table.String("customer_legal_organization").Nullable()
		table.String("customer_tribute").Nullable()
		table.ForeignUUID("issued_by_user_id").References("users").RestrictOnDelete()
		table.Enum("status", "pagado", "anulado").Default("pagado")
		table.Enum("payment_type", "efectivo", "transferencia", "tarjeta", "nequi", "daviplata", "mixto", "otro")
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("discount_total").Default(0)
		table.BigInteger("tax_total").Default(0)
		table.BigInteger("total").Default(0)
		table.Enum("electronic_status", "no_enviada", "pendiente", "enviada", "aceptada", "rechazada", "anulada").Default("no_enviada")
		table.String("electronic_number").Nullable()
		table.String("reference_code").Nullable()
		table.BigInteger("factus_id").Nullable()
		table.String("cufe").Nullable()
		table.Text("qr_code_value").Nullable()
		table.Text("electronic_error").Nullable()
		table.Integer("electronic_attempts").Default(0)
		table.Timestamp("electronic_sent_at").Nullable()
		table.Timestamp("electronic_accepted_at").Nullable()
		table.JSONB("electronic_request").Nullable()
		table.JSONB("electronic_response").Nullable()
		table.ForeignUUID("voided_by_user_id").Nullable().References("users").RestrictOnDelete()
		table.Text("void_reason").Nullable()
		table.Timestamp("voided_at").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("owner_id", "created_at")
		table.Index("status", "created_at")
		table.Index("payment_type")
		table.Index("electronic_status")
		table.Check("sales_subtotal_check", "subtotal >= 0")
		table.Check("sales_discount_total_check", "discount_total >= 0")
		table.Check("sales_tax_total_check", "tax_total >= 0")
		table.Check("sales_total_check", "total >= 0")
		table.Check("sales_total_sum_check", "total = subtotal + tax_total")
		table.Check("sales_electronic_attempts_check", "electronic_attempts >= 0")
	})
}
