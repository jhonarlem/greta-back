package seeders

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/numeric"

	"app/models"
)

type bulkConsultationTemplate struct {
	Reason       string
	Symptoms     string
	Diagnosis    string
	Treatment    string
	Observations string
	SKU          string
	Route        string
}

func bulkConsultationTemplates() []bulkConsultationTemplate {
	return []bulkConsultationTemplate{
		{"CONTROL ANUAL", "SIN SINTOMAS", "PACIENTE SANO", "NINGUNO", "EXAMEN GENERAL COMPLETO", productSKU(214), "OFTALMICA"},
		{"PICOR EN PIEL", "ENROJECIMIENTO LEVE", "DERMATITIS ALERGICA", "ANTIHISTAMINICO ORAL", "REVISAR ALIMENTACION", productSKU(216), "ORAL"},
		{"DOLOR ARTICULAR", "COJERA LEVE", "TRAUMATISMO LEVE", "ANALGESICO ORAL", "REPOSO POR CINCO DIAS", productSKU(218), "ORAL"},
		{"TOS PERSISTENTE", "TOS SECA NOCTURNA", "BRONQUITIS LEVE", "JARABE ANTITUSIGENO", "EVITAR CAMBIOS DE TEMPERATURA", productSKU(217), "ORAL"},
		{"VOMITO Y DIARREA", "DECAIMIENTO Y POCO APETITO", "GASTROENTERITIS LEVE", "PROBIOTICO Y ELECTROLITOS", "HIDRATACION ORAL EN CASA", productSKU(224), "ORAL"},
		{"INFECCION URINARIA", "ORINA FRECUENTE", "CISTITIS", "ANTIMICROBIANO ORAL", "AUMENTAR CONSUMO DE AGUA", productSKU(230), "ORAL"},
		{"DIFICULTAD RESPIRATORIA", "RESPIRACION RAPIDA", "BRONQUITIS MODERADA", "BRONCODILATADOR ORAL", "CONTROL EN SIETE DIAS", productSKU(232), "ORAL"},
		{"ALTERACION CARDIACA", "CANSANCIO AL CAMINAR", "SOPLO CARDIACO LEVE", "CARDIOTONICO ORAL", "ECOCARDIOGRAMA EN UN MES", productSKU(231), "ORAL"},
		{"OTITIS RECURRENTE", "SECRECION EN OIDO", "OTITIS EXTERNA", "LIMPIEZA AURICULAR Y GOTAS", "EVITAR MOJAR LAS OREJAS", productSKU(215), "OTICA"},
		{"HERIDA SUPERFICIAL", "LACERACION EN PATA", "HERIDA CONTAMINADA", "CURACION Y ANTISEPTICO", "CURACION DIARIA POR CINCO DIAS", productSKU(214), "TOPICA"},
		{"VACUNACION", "SIN SINTOMAS", "PACIENTE SANO", "VACUNA DE REFUERZO", "SIN REACCIONES ADVERSAS", productSKU(200), "SUBCUTANEA"},
		{"VALORACION PREQUIRURGICA", "SIN SINTOMAS", "APTO PARA CIRUGIA", "PERFIL PREANESTESICO", "AYUNO DE OCHO HORAS", productSKU(213), "ORAL"},
	}
}

func bulkVetEmails() []string {
	return []string{
		"veterinario@greta.com",
		"camila.rojas@greta.com",
		"santiago.mejia@greta.com",
		"valentina.castro@greta.com",
		"mateo.herrera@greta.com",
		"isabela.ramirez@greta.com",
		"felipe.arango@greta.com",
		"daniela.pinzon@greta.com",
		"andres.diaz@greta.com",
		"paula.jimenez@greta.com",
		"juanpablo.mejia@greta.com",
		"sara.toro@greta.com",
	}
}

func loadBulkVetMap(ctx context.Context) (map[string]uuid.UUID, error) {
	result := map[string]uuid.UUID{}
	for _, email := range bulkVetEmails() {
		vet, err := seedVeterinarianByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
		result[email] = vet.ID
	}
	return result, nil
}

func seedBulkConsultations(ctx context.Context, bySKU map[string]models.Product) error {
	vetsByEmail, err := loadBulkVetMap(ctx)
	if err != nil {
		return err
	}
	entries := extraBatchPets()
	templates := bulkConsultationTemplates()
	rows := make([]seedConsultation, 0, len(entries)+6)

	for index, pet := range entries {
		municipalityTemplate := templates[index%len(templates)]
		heartRate := 92
		respRate := 22
		temp := "38.50"
		if pet.Species == models.SpeciesGato {
			heartRate = 148
			respRate = 28
		} else if pet.Species == models.SpeciesConejo {
			heartRate = 185
			respRate = 40
		}
		at := time.Date(2026, time.Month(1+index%10), 3+index%20, 13+index%5, 15, 0, 0, time.UTC)
		rows = append(rows, seedConsultation{
			PetID: mustSeedPetID(ctx, pet.OwnerDocument, pet.Name), VetEmail: bulkVetEmails()[index%len(bulkVetEmails())],
			ConsultedAt: at, WeightKg: pet.CurrentWeightKg, TemperatureC: temp,
			HeartRate: heartRate, RespiratoryRate: respRate,
			Reason: municipalityTemplate.Reason, Symptoms: municipalityTemplate.Symptoms,
			Diagnosis: municipalityTemplate.Diagnosis, Treatment: municipalityTemplate.Treatment,
			Observations: municipalityTemplate.Observations,
			Products: []seedConsultationProduct{{
				SKU: municipalityTemplate.SKU, Quantity: numeric.MustParse("1.00"), Route: municipalityTemplate.Route,
			}},
		})
	}

	for index := 0; index < 6 && index < len(entries); index++ {
		pet := entries[index]
		at := time.Date(2026, time.Month(11+index%2), 5+index*3, 14+index%3, 30, 0, 0, time.UTC)
		rows = append(rows, seedConsultation{
			PetID: mustSeedPetID(ctx, pet.OwnerDocument, pet.Name), VetEmail: bulkVetEmails()[(index+3)%len(bulkVetEmails())],
			ConsultedAt: at, WeightKg: pet.CurrentWeightKg, TemperatureC: "38.40",
			HeartRate: 96, RespiratoryRate: 24,
			Reason: "CONTROL POSTERIOR", Symptoms: "SIN SINTOMAS", Diagnosis: "EVOLUCION FAVORABLE",
			Treatment: "MANTENER INDICACIONES", Observations: "ALTA MEDICA",
			Products: []seedConsultationProduct{{
				SKU: productSKU(214), Quantity: numeric.MustParse("1.00"), Route: "ORAL",
			}},
		})
	}

	defaultVet := vetsByEmail["veterinario@greta.com"]
	return createSeedConsultations(ctx, rows, defaultVet, bySKU, vetsByEmail)
}

func mustSeedPetID(ctx context.Context, ownerDocument, petName string) uuid.UUID {
	pet, err := seedPetByOwner(ctx, ownerDocument, petName)
	if err != nil {
		panic(fmt.Sprintf("no se encontró la mascota %s de %s: %v", petName, ownerDocument, err))
	}
	return pet.ID
}
