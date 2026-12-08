package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Appointments guarda las citas de una mascota con un veterinario
// El check evita rangos invertidos y los indices ayudan a buscar la agenda
func createAppointmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "appointments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("pet_id").References("pets").RestrictOnDelete()
		table.ForeignUUID("veterinarian_id").References("veterinarians").RestrictOnDelete()
		table.Timestamp("start_at")
		table.Timestamp("end_at")
		table.Text("reason")
		table.Enum("status", "programada", "en_atencion", "completada", "cancelada", "no_asistio").Default("programada")
		table.Timestamps()

		table.Index("veterinarian_id", "start_at")
		table.Index("pet_id", "start_at")
		table.Index("status")
		table.Check("appointments_range_check", "end_at > start_at")
	})
}
