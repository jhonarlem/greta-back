package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// ThirdParty crea un tercero base con rol de propietario
// La cuenta de usuario y los otros roles se agregan con estados o relaciones
var ThirdParty = factory.New(func(fake *factory.Faker) models.ThirdParty {
	email := fake.Unique().Email()
	dv := fake.Number(0, 9)

	return models.ThirdParty{
		IsOwner:        true,
		DocumentType:   fake.Pick(models.DocumentCC, models.DocumentCE, models.DocumentTI, models.DocumentPPT, models.DocumentNIT),
		DocumentNumber: fake.Unique().Alphanumeric(10),
		DV:             &dv,
		Name:           strings.ToUpper(fake.Name()),
		Email:          &email,
		Cellphone:      fake.PhoneNumber(),
		Street:         strings.ToUpper(fake.StreetAddress()),
	}
}).For("municipality", Municipality)

func Supplier(_ *factory.Faker, party *models.ThirdParty) {
	party.IsSupplier = true
}

func Employee(_ *factory.Faker, party *models.ThirdParty) {
	party.IsEmployee = true
}

// ConsumidorFinal deja el tercero por defecto para las ventas de mostrador
func ConsumidorFinal(_ *factory.Faker, party *models.ThirdParty) {
	party.IsOwner = true
	party.IsSupplier = false
	party.IsEmployee = false
	party.DocumentType = models.DocumentCC
	party.DocumentNumber = "222222222222"
	party.DV = nil
	party.Name = "CONSUMIDOR FINAL"
	party.Email = nil
	party.Cellphone = "0000000000"
	party.Street = "SIN DIRECCION"
}
