package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Las secuencias nativas de PostgreSQL generan los consecutivos
// Hay una para el POS interno, una para las facturas electronicas y una para las devoluciones
// nextval es atomico y no necesita bloquear una fila de contador
func createSaleConsecutiveSeq(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		create sequence pos_sale_consecutive_seq start 1;
		create sequence electronic_sale_consecutive_seq start 1;
		create sequence sale_return_consecutive_seq start 1;
	`)
	return err
}
