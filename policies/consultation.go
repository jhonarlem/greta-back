package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/actions"
	"app/models"
)

// CreateConsultation solo lo hace el veterinario
// El admin puede leer pero no atender
func CreateConsultation() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsVeterinario())
	}
}

func ViewAnyConsultation() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

// ViewConsultation deja al admin y a los veterinarios ver todo
// El propietario solo entra a las consultas de sus mascotas y si no responde 404
func ViewConsultation(consultation *models.Consultation) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin() || user.IsVeterinario() {
			return nil
		}

		owner, err := actions.OwnerForUser(ctx, user)
		if err != nil {
			return err
		}
		if owner == nil || consultation.Pet == nil || owner.ID != consultation.Pet.OwnerID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
