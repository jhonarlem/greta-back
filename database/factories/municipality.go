package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// Municipality crea un municipio de prueba con datos unicos
var Municipality = factory.New(func(fake *factory.Faker) models.Municipality {
	return models.Municipality{
		APIID:      int64(fake.Unique().Number(1, 2_000_000)),
		Code:       fake.Unique().Alphanumeric(5),
		Name:       strings.ToUpper(fake.City()),
		Department: strings.ToUpper(fake.State()),
	}
})
