package seeders

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/numeric"

	"app/models"
)

type extraConsultation struct {
	OwnerDocument string
	PetName       string
	VetEmail      string
	ConsultedAt   time.Time
	WeightKg      string
	TemperatureC  string
	HeartRate     int
	RespRate      int
	Reason        string
	Symptoms      string
	Diagnosis     string
	Treatment     string
	Observations  string
	Products      []seedConsultationProduct
}

func consultProduct(sku, route string) seedConsultationProduct {
	return seedConsultationProduct{SKU: sku, Quantity: numeric.MustParse("1.00"), Route: route}
}

func extraConsultationEntries() []extraConsultation {
	symptomsNormal := "SIN SINTOMAS"
	observationsNormal := "EVOLUCION FAVORABLE"
	return []extraConsultation{
		{
			OwnerDocument: "1032456789", PetName: "ROCKY", VetEmail: "veterinario@greta.com",
			ConsultedAt: time.Date(2026, 1, 20, 14, 0, 0, 0, time.UTC),
			WeightKg:    "18.20", TemperatureC: "38.40", HeartRate: 88, RespRate: 22,
			Reason: "CONTROL GENERAL", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "NINGUNO", Observations: observationsNormal,
		},
		{
			OwnerDocument: "1032456789", PetName: "NALA", VetEmail: "camila.rojas@greta.com",
			ConsultedAt: time.Date(2026, 2, 10, 15, 30, 0, 0, time.UTC),
			WeightKg:    "3.75", TemperatureC: "38.60", HeartRate: 148, RespRate: 28,
			Reason: "VACUNACION", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "VACUNA TRIPLE FELINA", Observations: "SIN REACCIONES",
			Products: []seedConsultationProduct{consultProduct(skuTripleFelina, "SUBCUTANEA")},
		},
		{
			OwnerDocument: "1032456790", PetName: "MAX", VetEmail: "santiago.mejia@greta.com",
			ConsultedAt: time.Date(2026, 2, 18, 14, 30, 0, 0, time.UTC),
			WeightKg:    "31.00", TemperatureC: "38.30", HeartRate: 82, RespRate: 20,
			Reason: "COJERA LEVE", Symptoms: "DOLOR EN PATA TRASERA IZQUIERDA", Diagnosis: "ESGUINCE LEVE", Treatment: "MELOXICAM Y REPOSO", Observations: "REVISAR EN OCHO DIAS",
		},
		{
			OwnerDocument: "1032456790", PetName: "SIMBA", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 3, 4, 15, 0, 0, 0, time.UTC),
			WeightKg:    "4.40", TemperatureC: "38.50", HeartRate: 152, RespRate: 30,
			Reason: "DESPARASITACION", Symptoms: symptomsNormal, Diagnosis: "CONTROL DE PARASITOS", Treatment: "FIPRONIL PIPETA", Observations: "APLICAR CADA MES",
			Products: []seedConsultationProduct{consultProduct(skuFipronil, "TOPICA")},
		},
		{
			OwnerDocument: "1032456791", PetName: "LUCA", VetEmail: "valentina.castro@greta.com",
			ConsultedAt: time.Date(2026, 3, 12, 14, 0, 0, 0, time.UTC),
			WeightKg:    "6.20", TemperatureC: "38.50", HeartRate: 104, RespRate: 24,
			Reason: "RASCADO EN PIEL", Symptoms: "ENROJECIMIENTO EN EL LOMO", Diagnosis: "DERMATITIS ALERGICA", Treatment: "ANTISEPTICO Y CUIDADO DE PIEL", Observations: "CAMBIO DE ALIMENTO",
			Products: []seedConsultationProduct{consultProduct(skuAntisepticoSpray, "TOPICA")},
		},
		{
			OwnerDocument: "1032456791", PetName: "MILO", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 3, 22, 16, 0, 0, 0, time.UTC),
			WeightKg:    "4.00", TemperatureC: "38.70", HeartRate: 156, RespRate: 30,
			Reason: "SECRECION OCULAR", Symptoms: "OJO IZQUIERDO LLOROSO", Diagnosis: "CONJUNTIVITIS LEVE", Treatment: "COLIRIO OFTALMOLOGICO", Observations: "APLICAR TRES VECES AL DIA",
			Products: []seedConsultationProduct{consultProduct(skuColirio, "OFTALMICA")},
		},
		{
			OwnerDocument: "1032456792", PetName: "THOR", VetEmail: "santiago.mejia@greta.com",
			ConsultedAt: time.Date(2026, 4, 6, 14, 0, 0, 0, time.UTC),
			WeightKg:    "38.20", TemperatureC: "38.20", HeartRate: 84, RespRate: 20,
			Reason: "VALORACION PREQUIRURGICA", Symptoms: symptomsNormal, Diagnosis: "APTO PARA CIRUGIA", Treatment: "PERFIL PREANESTESICO", Observations: "AYUNO DE OCHO HORAS",
		},
		{
			OwnerDocument: "1032456792", PetName: "ARENA", VetEmail: "camila.rojas@greta.com",
			ConsultedAt: time.Date(2026, 4, 15, 15, 30, 0, 0, time.UTC),
			WeightKg:    "22.10", TemperatureC: "38.40", HeartRate: 92, RespRate: 24,
			Reason: "VACUNACION", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "VACUNA BORDETELLA", Observations: "SIN REACCIONES",
			Products: []seedConsultationProduct{consultProduct(skuBordetella, "SUBCUTANEA")},
		},
		{
			OwnerDocument: "1032456793", PetName: "COCO", VetEmail: "isabela.ramirez@greta.com",
			ConsultedAt: time.Date(2026, 4, 24, 14, 30, 0, 0, time.UTC),
			WeightKg:    "29.50", TemperatureC: "38.30", HeartRate: 86, RespRate: 22,
			Reason: "SANGRE EN ENCIAS", Symptoms: "SENSIBILIDAD AL MASTICAR", Diagnosis: "GINGIVITIS", Treatment: "LIMPIEZA DENTAL Y CEPILLADO", Observations: "CONTROL EN TRES MESES",
			Products: []seedConsultationProduct{consultProduct(skuCepilloDental, "ORAL")},
		},
		{
			OwnerDocument: "1032456793", PetName: "PISTACHO", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 5, 5, 15, 0, 0, 0, time.UTC),
			WeightKg:    "0.08", TemperatureC: "41.20", HeartRate: 320, RespRate: 42,
			Reason: "CONTROL DE AVES", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "ALIMENTO BALANCEADO", Observations: "REVISAR CORTE DE PLUMAS",
			Products: []seedConsultationProduct{consultProduct(skuAlimentoAves, "ORAL")},
		},
		{
			OwnerDocument: "1032456794", PetName: "BRUNO", VetEmail: "veterinario@greta.com",
			ConsultedAt: time.Date(2026, 5, 13, 14, 0, 0, 0, time.UTC),
			WeightKg:    "12.40", TemperatureC: "38.50", HeartRate: 108, RespRate: 28,
			Reason: "DIFICULTAD RESPIRATORIA", Symptoms: "ESTORNUDOS Y RONQUIDO", Diagnosis: "SINDROME BRAQUICEFALICO LEVE", Treatment: "CUIDADOS Y CONTROL DE PESO", Observations: "EVITAR CALOR EXCESIVO",
		},
		{
			OwnerDocument: "1032456794", PetName: "GATUBELA", VetEmail: "camila.rojas@greta.com",
			ConsultedAt: time.Date(2026, 5, 25, 15, 30, 0, 0, time.UTC),
			WeightKg:    "3.85", TemperatureC: "38.60", HeartRate: 150, RespRate: 28,
			Reason: "DESPARASITACION", Symptoms: symptomsNormal, Diagnosis: "CONTROL DE PARASITOS", Treatment: "PRAZICANTEL", Observations: "REPETIR EN TRES MESES",
			Products: []seedConsultationProduct{consultProduct(skuPrazicantel, "ORAL")},
		},
		{
			OwnerDocument: "1032456795", PetName: "KIARA", VetEmail: "santiago.mejia@greta.com",
			ConsultedAt: time.Date(2026, 6, 3, 14, 30, 0, 0, time.UTC),
			WeightKg:    "16.50", TemperatureC: "38.40", HeartRate: 94, RespRate: 24,
			Reason: "CONTROL POSTQUIRURGICO", Symptoms: "HERIDA EN BUEN ESTADO", Diagnosis: "POSTOPERATORIO NORMAL", Treatment: "ANTISEPTICO LOCAL", Observations: "RETIRAR PUNTOS EN DIEZ DIAS",
			Products: []seedConsultationProduct{consultProduct(skuAntisepticoSpray, "TOPICA")},
		},
		{
			OwnerDocument: "1032456795", PetName: "SALEM", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 6, 14, 15, 0, 0, 0, time.UTC),
			WeightKg:    "4.50", TemperatureC: "38.50", HeartRate: 154, RespRate: 30,
			Reason: "VOMITO Y DIARREA", Symptoms: "DECAIMIENTO Y POCO APETITO", Diagnosis: "GASTROENTERITIS LEVE", Treatment: "METRONIDAZOL Y SUERO", Observations: "HIDRATACION ORAL EN CASA",
			Products: []seedConsultationProduct{consultProduct(skuMetronidazol, "ORAL"), consultProduct(skuSueroFisiologico, "SUBCUTANEA")},
		},
		{
			OwnerDocument: "1032456796", PetName: "TOBY", VetEmail: "veterinario@greta.com",
			ConsultedAt: time.Date(2026, 6, 23, 14, 0, 0, 0, time.UTC),
			WeightKg:    "11.10", TemperatureC: "38.40", HeartRate: 102, RespRate: 24,
			Reason: "CONTROL ANUAL", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "VACUNA MOQUILLO", Observations: "SIN REACCIONES",
			Products: []seedConsultationProduct{consultProduct(skuMoquillo, "SUBCUTANEA")},
		},
		{
			OwnerDocument: "1032456796", PetName: "CANELA", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 7, 2, 15, 30, 0, 0, time.UTC),
			WeightKg:    "1.60", TemperatureC: "38.80", HeartRate: 180, RespRate: 42,
			Reason: "CONTROL DE CONEJO", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "ALIMENTO Y HENO", Observations: "REVISAR DIENTES",
			Products: []seedConsultationProduct{consultProduct(skuAlimentoConejo, "ORAL")},
		},
		{
			OwnerDocument: "1032456797", PetName: "PELUSA", VetEmail: "valentina.castro@greta.com",
			ConsultedAt: time.Date(2026, 7, 11, 14, 0, 0, 0, time.UTC),
			WeightKg:    "5.30", TemperatureC: "38.50", HeartRate: 112, RespRate: 26,
			Reason: "LAGRIMEO CONSTANTE", Symptoms: "MANCHA EN OJO DERECHO", Diagnosis: "LAGRIMAL EXCESIVO", Treatment: "LIMPIEZA Y COLIRIO", Observations: "CONTROL EN DOS SEMANAS",
			Products: []seedConsultationProduct{consultProduct(skuColirio, "OFTALMICA")},
		},
		{
			OwnerDocument: "1032456797", PetName: "MANCHAS", VetEmail: "camila.rojas@greta.com",
			ConsultedAt: time.Date(2026, 7, 23, 15, 0, 0, 0, time.UTC),
			WeightKg:    "4.70", TemperatureC: "38.60", HeartRate: 146, RespRate: 28,
			Reason: "INFECCION URINARIA", Symptoms: "ORINA FRECUENTE", Diagnosis: "CISTITIS", Treatment: "DOXICICLINA", Observations: "AUMENTAR CONSUMO DE AGUA",
			Products: []seedConsultationProduct{consultProduct(skuDoxiciclina, "ORAL")},
		},
		{
			OwnerDocument: "1032456798", PetName: "CHOCOLATE", VetEmail: "santiago.mejia@greta.com",
			ConsultedAt: time.Date(2026, 8, 4, 14, 30, 0, 0, time.UTC),
			WeightKg:    "20.30", TemperatureC: "38.30", HeartRate: 90, RespRate: 22,
			Reason: "HERIDA EN LA PATA", Symptoms: "LACERACION SUPERFICIAL", Diagnosis: "HERIDA CONTAMINADA", Treatment: "CURACION Y ANTIBIOTICO", Observations: "CURACION DIARIA POR CINCO DIAS",
			Products: []seedConsultationProduct{consultProduct(skuEnrofloxacina, "INYECTABLE"), consultProduct(skuAntisepticoSpray, "TOPICA")},
		},
		{
			OwnerDocument: "1032456798", PetName: "NUBE", VetEmail: "veterinario@greta.com",
			ConsultedAt: time.Date(2026, 8, 14, 15, 0, 0, 0, time.UTC),
			WeightKg:    "3.55", TemperatureC: "38.60", HeartRate: 150, RespRate: 28,
			Reason: "ESTERILIZACION", Symptoms: symptomsNormal, Diagnosis: "APTA PARA CIRUGIA", Treatment: "VALORACION PREQUIRURGICA", Observations: "AYUNO DE OCHO HORAS",
		},
		{
			OwnerDocument: "36123456", PetName: "LOLA", VetEmail: "valentina.castro@greta.com",
			ConsultedAt: time.Date(2026, 8, 26, 14, 0, 0, 0, time.UTC),
			WeightKg:    "4.85", TemperatureC: "38.50", HeartRate: 110, RespRate: 24,
			Reason: "PICOR EN OREJAS", Symptoms: "SECRECION OSCURA EN OIDOS", Diagnosis: "OTITIS EXTERNA", Treatment: "LIMPIADOR DE OIDOS Y GOTAS", Observations: "REVISAR EN SIETE DIAS",
			Products: []seedConsultationProduct{consultProduct(skuLimpiadorOidos, "OTICA")},
		},
		{
			OwnerDocument: "16543210", PetName: "SIMON", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 9, 5, 15, 30, 0, 0, time.UTC),
			WeightKg:    "4.25", TemperatureC: "38.50", HeartRate: 150, RespRate: 28,
			Reason: "VACUNACION", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "VACUNA LEUCEMIA FELINA", Observations: "SIN REACCIONES",
			Products: []seedConsultationProduct{consultProduct(skuLeucemiaFelina, "SUBCUTANEA")},
		},
		{
			OwnerDocument: "52987654", PetName: "DULCE", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 9, 16, 14, 30, 0, 0, time.UTC),
			WeightKg:    "1.42", TemperatureC: "38.70", HeartRate: 188, RespRate: 44,
			Reason: "REVISION GENERAL", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "NINGUNO", Observations: "MANTENER ALIMENTACION",
		},
		{
			OwnerDocument: "1012345678", PetName: "TOMAS", VetEmail: "mateo.herrera@greta.com",
			ConsultedAt: time.Date(2026, 9, 28, 15, 0, 0, 0, time.UTC),
			WeightKg:    "2.25", TemperatureC: "28.40", HeartRate: 44, RespRate: 12,
			Reason: "CONTROL DE TORTUGA", Symptoms: symptomsNormal, Diagnosis: "PACIENTE SANO", Treatment: "CALCIO Y VITAMINA D", Observations: "REVISAR CAPARAZON",
			Products: []seedConsultationProduct{consultProduct(skuVitaminaB, "ORAL")},
		},
		{
			OwnerDocument: "1032456793", PetName: "COCO", VetEmail: "isabela.ramirez@greta.com",
			ConsultedAt: time.Date(2026, 10, 8, 14, 0, 0, 0, time.UTC),
			WeightKg:    "29.20", TemperatureC: "38.30", HeartRate: 84, RespRate: 22,
			Reason: "CONTROL DE PESO", Symptoms: symptomsNormal, Diagnosis: "SOBREPESO LEVE", Treatment: "ALIMENTO SENIOR Y EJERCICIO", Observations: "BAJAR DOS KILOS EN TRES MESES",
			Products: []seedConsultationProduct{consultProduct(skuAlimentoSenior, "ORAL")},
		},
		{
			OwnerDocument: "1032456790", PetName: "MAX", VetEmail: "santiago.mejia@greta.com",
			ConsultedAt: time.Date(2026, 10, 21, 15, 0, 0, 0, time.UTC),
			WeightKg:    "30.70", TemperatureC: "38.30", HeartRate: 84, RespRate: 20,
			Reason: "CONTROL POSTQUIRURGICO", Symptoms: "SIN DOLOR", Diagnosis: "RECUPERACION COMPLETA", Treatment: "ALTA MEDICA", Observations: "REANUDAR ACTIVIDAD GRADUAL",
		},
	}
}

func seedExtraConsultations(ctx context.Context, bySKU map[string]models.Product) error {
	vetsByEmail := map[string]uuid.UUID{}
	vetEmails := []string{
		"veterinario@greta.com",
		"camila.rojas@greta.com",
		"santiago.mejia@greta.com",
		"valentina.castro@greta.com",
		"mateo.herrera@greta.com",
		"isabela.ramirez@greta.com",
	}
	for _, email := range vetEmails {
		vet, err := seedVeterinarianByEmail(ctx, email)
		if err != nil {
			return err
		}
		vetsByEmail[email] = vet.ID
	}

	rows := make([]seedConsultation, 0, len(extraConsultationEntries()))
	for _, item := range extraConsultationEntries() {
		pet, err := seedPetByOwner(ctx, item.OwnerDocument, item.PetName)
		if err != nil {
			return fmt.Errorf("no se encontró la mascota %s para consultas extra: %w", item.PetName, err)
		}
		rows = append(rows, seedConsultation{
			PetID: pet.ID, VetEmail: item.VetEmail, ConsultedAt: item.ConsultedAt,
			WeightKg: item.WeightKg, TemperatureC: item.TemperatureC,
			HeartRate: item.HeartRate, RespiratoryRate: item.RespRate,
			Reason: item.Reason, Symptoms: item.Symptoms, Diagnosis: item.Diagnosis,
			Treatment: item.Treatment, Observations: item.Observations, Products: item.Products,
		})
	}

	defaultVet := vetsByEmail["veterinario@greta.com"]
	return createSeedConsultations(ctx, rows, defaultVet, bySKU, vetsByEmail)
}
