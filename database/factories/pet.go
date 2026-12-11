package factories

import (
	"strings"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Pet crea una mascota activa con su tercero propietario
// La raza el color la fecha y el peso llegan con datos de ejemplo
var Pet = factory.New(func(fake *factory.Faker) models.Pet {
	breed := strings.ToUpper(fake.Word())
	color := strings.ToUpper(fake.Word())
	birthDate := fake.PastDate(365 * 24 * time.Hour)
	weight := fake.Decimal(1, 40, 2)

	return models.Pet{
		Name:            strings.ToUpper(fake.FirstName()),
		Species:         fake.Pick(models.SpeciesPerro, models.SpeciesGato, models.SpeciesAve, models.SpeciesConejo, models.SpeciesReptil, models.SpeciesOtro),
		Breed:           &breed,
		Sex:             fake.Pick(models.SexMacho, models.SexHembra),
		BirthDateApprox: &birthDate,
		Color:           &color,
		Neutered:        fake.Boolean(50),
		CurrentWeightKg: &weight,
		Status:          models.PetStatusActiva,
	}
}).For("owner", ThirdParty)

func InactivePet(_ *factory.Faker, pet *models.Pet) {
	pet.Status = models.PetStatusInactiva
}

func DeceasedPet(_ *factory.Faker, pet *models.Pet) {
	pet.Status = models.PetStatusFallecida
}
