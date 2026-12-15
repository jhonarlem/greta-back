package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// Sale crea una venta del POS pagada sin lineas ni pagos para pruebas de listado y permisos
// El consecutivo es distinto de las secuencias para no chocar con las ventas reales
var Sale = factory.New(func(fake *factory.Faker) models.Sale {
	return models.Sale{
		ConsecutiveNumber:  "POS-" + strings.ToUpper(fake.Unique().Alphanumeric(6)),
		Status:             models.SalePagado,
		Subtotal:           0,
		DiscountTotal:      0,
		TaxTotal:           0,
		Total:              0,
		ElectronicStatus:   models.ElectronicNoAplica,
		ElectronicAttempts: 0,
	}
}).For("owner", ThirdParty).For("issued_by_user", User)
