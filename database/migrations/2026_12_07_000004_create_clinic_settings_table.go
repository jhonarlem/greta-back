package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// ClinicSettings guarda la configuracion singleton de la veterinaria
// Decide si la clinica factura electronicamente y de donde salen los prefijos de los consecutivos
func createClinicSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "clinic_settings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("business_name")
		table.String("trade_name").Nullable()
		table.String("nit")
		table.Integer("dv").Nullable()
		table.String("economic_activity").Nullable()
		table.String("address")
		table.String("phone")
		table.String("email")
		table.ForeignUUID("municipality_id").References("municipalities").RestrictOnDelete()
		table.Text("logo_url").Nullable()
		table.Boolean("is_electronic_invoicing_enabled").Default(false)
		table.Integer("factus_numbering_range_id").Nullable()
		table.Integer("factus_credit_note_range_id").Nullable()
		table.String("pos_prefix").Default("POS")
		table.String("electronic_prefix").Default("FE")
		table.String("return_prefix").Default("NC")
		table.Timestamps()
	})
}
