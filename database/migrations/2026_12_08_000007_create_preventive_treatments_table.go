package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// PreventiveTreatments guarda vacunas y desparasitaciones de una mascota
// La consulta es opcional porque el tratamiento tambien se puede aplicar aparte
// Cuando el tipo es vacuna el lote y el laboratorio son obligatorios
func createPreventiveTreatmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "preventive_treatments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("pet_id").References("pets").RestrictOnDelete()
		table.ForeignUUID("consultation_id").Nullable().References("consultations").RestrictOnDelete()
		table.ForeignUUID("veterinarian_id").References("veterinarians").RestrictOnDelete()
		table.ForeignUUID("product_id").Nullable().References("products").RestrictOnDelete()
		table.Enum("type", "vacuna", "desparasitacion", "otro")
		table.String("biological_name")
		table.String("laboratory").Nullable()
		table.String("lot").Nullable()
		table.Date("lot_expiration_date").Nullable()
		table.Date("application_date")
		table.Date("next_dose_date").Nullable()
		table.String("administered_dose").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("pet_id", "application_date")
		table.Index("veterinarian_id", "application_date")
		table.Index("next_dose_date")
		table.Index("product_id")
		table.Check(
			"preventive_treatments_next_dose_check",
			"next_dose_date is null or next_dose_date > application_date",
		)
		table.Check(
			"preventive_treatments_lot_expiration_check",
			"lot_expiration_date is null or lot_expiration_date >= application_date",
		)
		table.Check(
			"preventive_treatments_vacuna_lot_check",
			"type <> 'vacuna' or (lot is not null and btrim(lot) <> '' and laboratory is not null and btrim(laboratory) <> '')",
		)
	})
}
