package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// Consultation crea una consulta de ejemplo sin cita
// Los signos vitales se llenan con valores normales
var Consultation = factory.New(func(fake *factory.Faker) models.Consultation {
	weight := fake.Decimal(1, 40, 2)
	temperature := fake.Decimal(36, 40, 1)
	heartRate := fake.Number(60, 140)
	respiratoryRate := fake.Number(10, 40)
	symptoms := strings.ToUpper(fake.Sentence())
	treatment := strings.ToUpper(fake.Sentence())
	observations := strings.ToUpper(fake.Sentence())

	return models.Consultation{
		ConsultedAt:     fake.Now(),
		WeightKg:        &weight,
		TemperatureC:    &temperature,
		HeartRate:       &heartRate,
		RespiratoryRate: &respiratoryRate,
		Reason:          strings.ToUpper(fake.Sentence()),
		Symptoms:        &symptoms,
		Diagnosis:       strings.ToUpper(fake.Sentence()),
		Treatment:       &treatment,
		Observations:    &observations,
	}
}).For("pet", Pet).For("veterinarian", Veterinarian)
