package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// Usuarios de demostracion: las tres cuentas base se conservan y todas usan password.
// Se puede correr varias veces porque busca por correo.
type seedUser struct {
	Name     string
	Email    string
	Role     models.Role
	IsActive bool
}

func seedUserEntries() []seedUser {
	base := []seedUser{
		{Name: "ADMINISTRADOR", Email: "admin@greta.com", Role: models.RoleAdmin, IsActive: true},
		{Name: "VETERINARIO", Email: "veterinario@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "PROPIETARIO", Email: "propietario@greta.com", Role: models.RolePropietario, IsActive: true},
		{Name: "PROPIETARIO INACTIVO", Email: "propietario.inactivo@greta.com", Role: models.RolePropietario, IsActive: false},

		{Name: "MARIA FERNANDA LOPEZ", Email: "administracion@greta.com", Role: models.RoleAdmin, IsActive: true},

		{Name: "DRA. CAMILA ROJAS", Email: "camila.rojas@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DR. SANTIAGO MEJIA", Email: "santiago.mejia@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DRA. VALENTINA CASTRO", Email: "valentina.castro@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DR. MATEO HERRERA", Email: "mateo.herrera@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DRA. ISABELA RAMIREZ", Email: "isabela.ramirez@greta.com", Role: models.RoleVeterinario, IsActive: true},

		{Name: "LAURA MARTINEZ", Email: "laura.martinez@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "CARLOS ANDRADE", Email: "carlos.andrade@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "PAOLA RAMIREZ", Email: "paola.ramirez@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "DIEGO CASTILLO", Email: "diego.castillo@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "NATALIA GOMEZ", Email: "natalia.gomez@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "JORGE VARGAS", Email: "jorge.vargas@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "DANIELA MORENO", Email: "daniela.moreno@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "FELIPE CARDENAS", Email: "felipe.cardenas@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "MARCELA SUAREZ", Email: "marcela.suarez@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "ANDRES PINEDA", Email: "andres.pineda@gmail.com", Role: models.RolePropietario, IsActive: true},
	}
	return append(base, extraBatchUsers()...)
}

func users(ctx context.Context) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	for _, user := range seedUserEntries() {
		exists, err := model.Query[models.User]().
			WhereEq("email", user.Email).
			Exists(ctx)
		if err != nil {
			return err
		}

		if exists {
			existing, err := seedUserByEmail(ctx, user.Email)
			if err != nil {
				return err
			}
			if err := model.Update(ctx, &existing, db.Values{
				"name":      user.Name,
				"password":  password,
				"role":      user.Role,
				"is_active": user.IsActive,
			}); err != nil {
				return err
			}
			continue
		}

		if err := model.Create(ctx, &models.User{
			Name:     user.Name,
			Email:    user.Email,
			Password: password,
			Role:     user.Role,
			IsActive: user.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}
