package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User crea una cuenta base de propietario activa
// Los estados de abajo sirven para probar los otros dos roles y el caso de cuenta inactiva
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.RolePropietario,
		IsActive:        true,
	}
})

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
}

func Veterinario(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleVeterinario
}

func Inactive(_ *factory.Faker, user *models.User) {
	user.IsActive = false
}

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
