package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/actions"
	"app/models"
)

// CreatePet deja que cualquier usuario autenticado registre una mascota
// El handler decide a nombre de quien queda cada rol
func CreatePet() auth.Ability[models.User] {
	return func(_ context.Context, _ *models.User) error {
		return nil
	}
}

func ViewPet(pet *models.Pet) auth.Ability[models.User] {
	return ownerOrStaff(pet)
}

func UpdatePet(pet *models.Pet) auth.Ability[models.User] {
	return ownerOrStaff(pet)
}

// DeletePet solo deja al admin porque una mascota puede tener historia clinica
func DeletePet(_ *models.Pet) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// ownerOrStaff deja pasar al admin y al veterinario
// El propietario solo entra si la mascota es de su tercero y si no responde 404
func ownerOrStaff(pet *models.Pet) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin() || user.IsVeterinario() {
			return nil
		}

		owner, err := actions.OwnerForUser(ctx, user)
		if err != nil {
			return err
		}
		if owner == nil || owner.ID != pet.OwnerID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
