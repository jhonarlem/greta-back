package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/actions"
	"app/models"
)

// CreateSale lo puede hacer el admin o un veterinario
func CreateSale() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.IsVeterinario())
	}
}

func ViewAnySale() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

// ViewSale deja al admin ver todo, al veterinario lo que emitio
// y al propietario solo sus ventas. Si no es suya responde 404
func ViewSale(sale *models.Sale) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		if user.IsVeterinario() {
			if sale.IssuedByUserID == user.ID {
				return nil
			}
			return auth.DenyAsNotFound()
		}

		owner, err := actions.OwnerForUser(ctx, user)
		if err != nil {
			return err
		}
		if owner == nil || sale.OwnerID == nil || *sale.OwnerID != owner.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// VoidSale es solo para el admin
func VoidSale(_ *models.Sale) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}
