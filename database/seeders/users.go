package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// Estos usuarios son solo para probar a mano los roles del sistema
// Todos usan la clave password y se pueden volver a sembrar sin duplicarse
type seedUser struct {
	Name   string
	Email  string
	Role   models.Role
	Active bool
}

func users(ctx context.Context) error {
	seed := []seedUser{
		{Name: "ADMINISTRADOR", Email: "admin@greta.com", Role: models.RoleAdmin, Active: true},
		{Name: "VETERINARIO", Email: "veterinario@greta.com", Role: models.RoleVeterinario, Active: true},
		{Name: "PROPIETARIO", Email: "propietario@greta.com", Role: models.RolePropietario, Active: true},
		{Name: "PROPIETARIO INACTIVO", Email: "propietario.inactivo@greta.com", Role: models.RolePropietario, Active: false},
	}

	for _, user := range seed {
		password, err := hash.Make(ctx, "password")
		if err != nil {
			return err
		}

		modelUser, created, err := model.FirstOrCreate[models.User](ctx, db.Values{"email": user.Email}, db.Values{
			"name":     user.Name,
			"password": password,
			"role":     user.Role,
			"active":   user.Active,
		})
		if err != nil {
			return err
		}

		// FirstOrCreate no actualiza filas existentes, entonces corregimos el nombre
		if !created && modelUser.Name != user.Name {
			if err := model.Update(ctx, &modelUser, db.Values{"name": user.Name}); err != nil {
				return err
			}
		}
	}

	return nil
}
