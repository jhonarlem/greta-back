package factories

import (
	"fmt"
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
		DocumentNumber: fmt.Sprintf("10%08d", fake.Unique().Number(0, 99999999)),
		DV:             &dv,
		Name:           strings.ToUpper(fake.Name()),
		Email:          &email,
		Cellphone:      fmt.Sprintf("3%09d", fake.Number(0, 999999999)),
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
