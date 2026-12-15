package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// SalePayments guarda los pagos de la venta y los seriales de transferencia
func createSalePaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_payments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("sale_id").References("sales").RestrictOnDelete()
		table.Enum("method", "efectivo", "transferencia", "tarjeta", "nequi", "daviplata", "otro")
		table.BigInteger("amount")
		table.BigInteger("received").Nullable()
		table.BigInteger("change").Nullable()
		table.String("reference").Nullable()
		table.Timestamps()

		table.Index("sale_id")
		table.Index("method")
		table.Check("sale_payments_amount_check", "amount > 0")
		table.Check("sale_payments_received_check", "received is null or received >= 0")
		table.Check("sale_payments_change_check", "change is null or change >= 0")
		table.Check(
			"sale_payments_cash_check",
			"method <> 'efectivo' or (received is not null and received >= amount and change = received - amount)",
		)
		table.Check(
			"sale_payments_non_cash_check",
			"method = 'efectivo' or (received is null and change is null)",
		)
		table.Check(
			"sale_payments_transfer_reference_check",
			"method <> 'transferencia' or (reference is not null and reference <> '')",
		)
	})
}
