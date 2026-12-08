package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewAnyVeterinarian deja que cualquier usuario autenticado vea el catalogo
// El catalogo se usa para agendar citas
func ViewAnyVeterinarian() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

func ViewVeterinarian(_ *models.Veterinarian) auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

func CreateVeterinarian() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// UpdateVeterinarian deja al admin o al mismo veterinario
// El handler limita al veterinario a cambiar solo su especialidad
func UpdateVeterinarian(veterinarian *models.Veterinarian) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || veterinarian.UserID == user.ID)
	}
}

func DeleteVeterinarian(_ *models.Veterinarian) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}
