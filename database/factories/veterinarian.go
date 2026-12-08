package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// Veterinarian crea un perfil activo ligado a una cuenta con rol veterinario
// La tarjeta profesional lleva un prefijo para que se vea como una tarjeta real
var Veterinarian = factory.New(func(fake *factory.Faker) models.Veterinarian {
	card := strings.ToUpper(fake.Unique().Alphanumeric(10))
	specialty := strings.ToUpper(fake.Word())

	return models.Veterinarian{
		ProfessionalCard: "COMVEZCOL-" + card,
		Specialty:        &specialty,
		IsActive:         true,
	}
}).For("user", User.State(Veterinario))

func InactiveVeterinarian(_ *factory.Faker, veterinarian *models.Veterinarian) {
	veterinarian.IsActive = false
}
