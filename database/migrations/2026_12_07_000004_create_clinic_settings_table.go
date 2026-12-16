package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// ClinicSettings guarda la configuracion singleton de la veterinaria
// Incluye los datos fiscales de la empresa y el interruptor de facturacion electronica
func createClinicSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "clinic_settings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("business_name")
		table.String("trade_name").Nullable()
		table.String("nit")
		table.Integer("dv").Nullable()
		table.String("economic_activity").Nullable()
		table.String("organization_type").Default("PERSONA JURIDICA")
		table.Boolean("is_vat_responsible").Default(false)
		table.String("registration_code").Nullable()
		table.JSONB("fiscal_responsibilities").Default(`["R-99-PN"]`)
		table.String("address")
		table.String("phone")
		table.String("email")
		table.ForeignUUID("municipality_id").References("municipalities").RestrictOnDelete()
		table.Text("logo_url").Nullable()
		table.Boolean("is_electronic_invoicing_enabled").Default(false)
		table.Timestamps()
	})
}
