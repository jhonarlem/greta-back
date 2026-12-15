package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Third parties guarda la identidad fiscal de propietarios proveedores y empleados
// Un tercero puede tener varios roles al mismo tiempo por eso se usan booleanos
// Los campos fiscales traen defaults para registrar clientes rapido en clinicas no obligadas a facturar electronicamente
func createThirdPartiesTable(ctx context.Context) error {
	return schema.Create(ctx, "third_parties", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Nullable().Unique().References("users").RestrictOnDelete()
		table.Boolean("is_owner").Default(false)
		table.Boolean("is_supplier").Default(false)
		table.Boolean("is_employee").Default(false)
		table.Boolean("is_active").Default(true)
		table.Enum("document_type", "CC", "CE", "TI", "PPT", "NIT")
		table.String("document_number").Unique()
		table.Integer("dv").Nullable()
		table.String("company").Nullable()
		table.String("name")
		table.String("email").Nullable()
		table.String("cellphone").Length(30)
		table.ForeignUUID("municipality_id").References("municipalities").RestrictOnDelete()
		table.String("street")
		table.String("organization_type").Default("PERSONA NATURAL")
		table.String("tribute").Default("NO RESPONSABLE")
		table.Text("fiscal_responsibilities").Default("R-99-PN")
		table.Timestamps()

		table.Index("municipality_id")
		table.Index("is_owner")
		table.Index("is_supplier")
		table.Index("is_employee")
		table.Check("third_parties_role_check", "is_owner or is_supplier or is_employee")
	})
}
