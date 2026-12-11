package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/actions"
	"app/models"
)

// CreatePreventiveTreatment lo puede hacer el veterinario o el admin
// El admin puede ser veterinario y aplicar vacunas en su propio negocio
func CreatePreventiveTreatment() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.IsVeterinario())
	}
}

func ViewAnyPreventiveTreatment() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

// ViewPreventiveTreatment deja al admin y a los veterinarios ver todo
// El propietario solo entra a los tratamientos de sus mascotas y si no responde 404
func ViewPreventiveTreatment(treatment *models.PreventiveTreatment) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin() || user.IsVeterinario() {
			return nil
		}

		owner, err := actions.OwnerForUser(ctx, user)
		if err != nil {
			return err
		}
		if owner == nil || treatment.Pet == nil || owner.ID != treatment.Pet.OwnerID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
