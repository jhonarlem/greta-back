package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Consultations guarda la atencion clinica de una mascota
// Los signos vitales y las notas son opcionales pero el motivo y el diagnostico son obligatorios
func createConsultationsTable(ctx context.Context) error {
	return schema.Create(ctx, "consultations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("appointment_id").Nullable().Unique().References("appointments").RestrictOnDelete()
		table.ForeignUUID("pet_id").References("pets").RestrictOnDelete()
		table.ForeignUUID("veterinarian_id").References("veterinarians").RestrictOnDelete()
		table.Timestamp("consulted_at")
		table.Decimal("weight_kg", 6, 2).Nullable()
		table.Decimal("temperature_c", 4, 2).Nullable()
		table.Integer("heart_rate").Nullable()
		table.Integer("respiratory_rate").Nullable()
		table.Text("reason")
		table.Text("symptoms").Nullable()
		table.Text("diagnosis")
		table.Text("treatment").Nullable()
		table.Text("observations").Nullable()
		table.Timestamps()

		table.Index("pet_id", "consulted_at")
		table.Index("veterinarian_id", "consulted_at")
		table.Check("consultations_weight_check", "weight_kg is null or weight_kg > 0")
		table.Check("consultations_temperature_check", "temperature_c is null or temperature_c > 0")
		table.Check("consultations_heart_rate_check", "heart_rate is null or heart_rate > 0")
		table.Check("consultations_respiratory_rate_check", "respiratory_rate is null or respiratory_rate > 0")
	})
}
