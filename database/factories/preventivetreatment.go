package factories

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// PreventiveTreatment crea una vacuna aplicada hace un mes con proxima dosis
// Los textos van en mayusculas porque el handler y el seeder guardan asi
var PreventiveTreatment = factory.New(func(fake *factory.Faker) models.PreventiveTreatment {
	laboratory := strings.ToUpper(fake.Word())
	lot := strings.ToUpper(fake.Unique().Alphanumeric(8))
	dose := strings.ToUpper(fake.Word())
	notes := strings.ToUpper(fake.Sentence())
	application := date.Of(fake.Now()).AddDays(-30)
	nextDose := application.AddDays(365)

	return models.PreventiveTreatment{
		Type:             models.PreventiveTreatmentVacuna,
		BiologicalName:   strings.ToUpper(fake.Word()),
		Laboratory:       &laboratory,
		Lot:              &lot,
		ApplicationDate:  application,
		NextDoseDate:     &nextDose,
		AdministeredDose: &dose,
		Notes:            &notes,
	}
}).For("pet", Pet).For("veterinarian", Veterinarian)
