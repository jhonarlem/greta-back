package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewAnyProduct deja que el admin y el veterinario consulten el catalogo
// El propietario no lista productos ni insumos
func ViewAnyProduct() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.IsVeterinario())
	}
}

func ViewProduct(_ *models.Product) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin() || user.IsVeterinario())
	}
}

func CreateProduct() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func UpdateProduct(_ *models.Product) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func DeleteProduct(_ *models.Product) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin())
	}
}
