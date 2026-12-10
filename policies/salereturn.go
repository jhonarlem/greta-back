package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// CreateSaleReturn lo puede hacer el admin o el veterinario que emitio la venta
func CreateSaleReturn(sale *models.Sale) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		if user.IsVeterinario() {
			if sale.IssuedByUserID == user.ID {
				return nil
			}
			return auth.DenyAsNotFound()
		}

		return auth.Allow(false)
	}
}

// ViewSaleReturn usa los mismos permisos de la venta original
func ViewSaleReturn(saleReturn *models.SaleReturn) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if saleReturn.Sale == nil {
			return auth.DenyAsNotFound()
		}

		return ViewSale(saleReturn.Sale)(ctx, user)
	}
}
