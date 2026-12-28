package seeders

import (
	"context"
	"fmt"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type seedConsultationProduct struct {
	SKU      string
	Quantity numeric.Decimal
	Route    string
}

type seedConsultation struct {
	PetID           uuid.UUID
	VetEmail        string
	ConsultedAt     time.Time
	WeightKg        string
	TemperatureC    string
	HeartRate       int
	RespiratoryRate int
	Reason          string
	Symptoms        string
	Diagnosis       string
	Treatment       string
	Observations    string
	Products        []seedConsultationProduct
}

// Consultations deja un historial clinico realista de LUNA y MICHI
// Se puede correr varias veces porque busca por mascota y fecha de consulta
func consultations(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "pets"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "veterinarians"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "products"); err != nil {
		return err
	}

	owner, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", "1020304050").
		First(ctx)
	if err != nil {
		return err
	}

	luna, err := model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", "LUNA").
		First(ctx)
	if err != nil {
		return err
	}
	michi, err := model.Query[models.Pet]().
		WhereEq("owner_id", owner.ID).
		WhereEq("name", "MICHI").
		First(ctx)
	if err != nil {
		return err
	}

	user, err := model.Query[models.User]().
		WhereEq("email", "veterinario@greta.com").
		First(ctx)
	if err != nil {
		return err
	}
	veterinarian, err := model.Query[models.Veterinarian]().
		WhereEq("user_id", user.ID).
		First(ctx)
	if err != nil {
		return err
	}

	rows, err := model.Query[models.Product]().Get(ctx)
	if err != nil {
		return err
	}
	bySKU := make(map[string]models.Product, len(rows))
	for _, product := range rows {
		bySKU[product.SKU] = product
	}

	seed := []seedConsultation{
		{
			PetID:           luna.ID,
			ConsultedAt:     time.Date(2026, 1, 15, 13, 0, 0, 0, time.UTC),
			WeightKg:        "10.50",
			TemperatureC:    "38.40",
			HeartRate:       92,
			RespiratoryRate: 22,
			Reason:          "CONTROL ANUAL",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "VACUNA ANTIRRABICA",
			Observations:    "ESQUEMA DE VACUNACION AL DIA",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaAntirrabica, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     time.Date(2026, 3, 10, 14, 0, 0, 0, time.UTC),
			WeightKg:        "11.20",
			TemperatureC:    "38.60",
			HeartRate:       96,
			RespiratoryRate: 24,
			Reason:          "DESPARASITACION",
			Symptoms:        "HECES BLANDAS",
			Diagnosis:       "PARASITOS INTESTINALES",
			Treatment:       "DESPARASITANTE ORAL",
			Observations:    "SE INDICA REPETIR EN 15 DIAS",
			Products: []seedConsultationProduct{
				{SKU: skuDesparasitanteCanino, Quantity: numeric.MustParse("1.00"), Route: "ORAL"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     time.Date(2026, 5, 22, 15, 0, 0, 0, time.UTC),
			WeightKg:        "11.80",
			TemperatureC:    "38.20",
			HeartRate:       104,
			RespiratoryRate: 26,
			Reason:          "COJERA MIEMBRO POSTERIOR",
			Symptoms:        "DOLOR AL CAMINAR",
			Diagnosis:       "TRAUMATISMO LEVE",
			Treatment:       "MELOXICAM 5 MG",
			Observations:    "REPOSO POR 5 DIAS",
			Products: []seedConsultationProduct{
				{SKU: skuMeloxicam, Quantity: numeric.MustParse("1.00"), Route: "ORAL"},
			},
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     time.Date(2026, 8, 14, 13, 30, 0, 0, time.UTC),
			WeightKg:        "12.30",
			TemperatureC:    "38.50",
			HeartRate:       88,
			RespiratoryRate: 20,
			Reason:          "CONTROL DE PESO",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "SOBREPESO LEVE",
			Treatment:       "DIETA Y EJERCICIO",
			Observations:    "BAJAR 500 GRAMOS",
		},
		{
			PetID:           luna.ID,
			ConsultedAt:     time.Date(2026, 11, 5, 14, 30, 0, 0, time.UTC),
			WeightKg:        "12.50",
			TemperatureC:    "38.30",
			HeartRate:       90,
			RespiratoryRate: 21,
			Reason:          "VACUNACION ANUAL",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "VACUNA POLIVALENTE",
			Observations:    "SIN REACCIONES",
			Products: []seedConsultationProduct{
				{SKU: skuVacunaPolivalente, Quantity: numeric.MustParse("1.00"), Route: "SUBCUTANEA"},
			},
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     time.Date(2026, 2, 3, 15, 0, 0, 0, time.UTC),
			WeightKg:        "3.80",
			TemperatureC:    "38.50",
			HeartRate:       140,
			RespiratoryRate: 28,
			Reason:          "CONTROL ANUAL",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PACIENTE SANO",
			Treatment:       "NINGUNO",
			Observations:    "BUEN ESTADO GENERAL",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     time.Date(2026, 4, 18, 16, 0, 0, 0, time.UTC),
			WeightKg:        "3.95",
			TemperatureC:    "38.70",
			HeartRate:       148,
			RespiratoryRate: 30,
			Reason:          "RASCADO DE OIDO",
			Symptoms:        "SECRECION EN OIDO DERECHO",
			Diagnosis:       "OTITIS EXTERNA",
			Treatment:       skuAmoxicilina,
			Observations:    "LIMPIEZA CON SOLUCION FISIOLOGICA",
			Products: []seedConsultationProduct{
				{SKU: skuAmoxicilina, Quantity: numeric.MustParse("1.00"), Route: "ORAL"},
			},
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     time.Date(2026, 6, 27, 14, 0, 0, 0, time.UTC),
			WeightKg:        "4.05",
			TemperatureC:    "38.60",
			HeartRate:       136,
			RespiratoryRate: 26,
			Reason:          "LESIONES EN LA PIEL",
			Symptoms:        "PICOR Y CAIDA DE PELO",
			Diagnosis:       "DERMATITIS ALERGICA",
			Treatment:       "SHAMPOO MEDICADO",
			Observations:    "REVISAR ALIMENTACION",
			Products: []seedConsultationProduct{
				{SKU: skuShampooAntipulgas, Quantity: numeric.MustParse("1.00"), Route: "TOPICA"},
			},
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     time.Date(2026, 9, 9, 15, 30, 0, 0, time.UTC),
			WeightKg:        "4.15",
			TemperatureC:    "38.50",
			HeartRate:       142,
			RespiratoryRate: 27,
			Reason:          "DESPARASITACION",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "CONTROL DE PARASITOS",
			Treatment:       "DESPARASITANTE",
			Observations:    "REPETIR EN 21 DIAS",
		},
		{
			PetID:           michi.ID,
			ConsultedAt:     time.Date(2026, 11, 21, 16, 30, 0, 0, time.UTC),
			WeightKg:        "4.20",
			TemperatureC:    "38.40",
			HeartRate:       138,
			RespiratoryRate: 25,
			Reason:          "CONTROL DE PESO",
			Symptoms:        "SIN SINTOMAS",
			Diagnosis:       "PESO ADECUADO",
			Treatment:       "NINGUNO",
			Observations:    "MANTENER DIETA ACTUAL",
		},
	}

	if err := createSeedConsultations(ctx, seed, veterinarian.ID, bySKU); err != nil {
		return err
	}
	if err := seedExtraConsultations(ctx, bySKU); err != nil {
		return err
	}
	if err := seedBulkConsultations(ctx, bySKU); err != nil {
		return err
	}

	if err := model.Update(ctx, &luna, db.Values{"current_weight_kg": numeric.MustParse("12.50")}); err != nil {
		return err
	}
	if err := model.Update(ctx, &michi, db.Values{"current_weight_kg": numeric.MustParse("4.20")}); err != nil {
		return err
	}

	return nil
}

func createSeedConsultations(
	ctx context.Context,
	seed []seedConsultation,
	veterinarianID uuid.UUID,
	bySKU map[string]models.Product,
	vetsByEmail ...map[string]uuid.UUID,
) error {
	for _, item := range seed {
		vetID := veterinarianID
		if item.VetEmail != "" && len(vetsByEmail) > 0 {
			if id, ok := vetsByEmail[0][item.VetEmail]; ok {
				vetID = id
			}
		}
		weight := numeric.MustParse(item.WeightKg)
		temperature := numeric.MustParse(item.TemperatureC)
		symptoms := item.Symptoms
		treatment := item.Treatment
		observations := item.Observations

		consultation, created, err := model.FirstOrCreate[models.Consultation](ctx, db.Values{
			"pet_id":       item.PetID,
			"consulted_at": item.ConsultedAt,
		}, db.Values{
			"veterinarian_id":  vetID,
			"consulted_at":     item.ConsultedAt,
			"weight_kg":        weight,
			"temperature_c":    temperature,
			"heart_rate":       item.HeartRate,
			"respiratory_rate": item.RespiratoryRate,
			"reason":           item.Reason,
			"symptoms":         symptoms,
			"diagnosis":        item.Diagnosis,
			"treatment":        treatment,
			"observations":     observations,
		})
		if err != nil {
			return err
		}
		if !created {
			continue
		}

		for _, line := range item.Products {
			product, ok := bySKU[line.SKU]
			if !ok {
				return fmt.Errorf("no existe el producto %s para el seeder de consultas", line.SKU)
			}
			if product.TrackStock && product.CurrentStock.Cmp(line.Quantity) < 0 {
				return fmt.Errorf("no hay stock suficiente del producto %s para el seeder de consultas", line.SKU)
			}

			unitPrice := 0.0
			if product.SalePrice != nil {
				unitPrice = *product.SalePrice
			}
			route := line.Route
			if err := model.Create(ctx, &models.ConsultationProduct{
				ConsultationID:      consultation.ID,
				ProductID:           product.ID,
				Quantity:            line.Quantity,
				UnitPrice:           unitPrice,
				AdministrationRoute: &route,
			}); err != nil {
				return err
			}

			if product.TrackStock {
				newStock := product.CurrentStock.Sub(line.Quantity)
				if err := model.Update(ctx, &product, db.Values{"current_stock": newStock}); err != nil {
					return err
				}
				product.CurrentStock = newStock
				bySKU[line.SKU] = product
			}
		}
	}

	return nil
}
