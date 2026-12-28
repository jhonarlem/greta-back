package seeders

import (
	"context"
	"fmt"
	"uuid"

	"app/models"
)

type extraPreventivePet struct {
	OwnerDocument string
	PetName       string
	VetEmail      string
	Vaccine       string
	Dewormer      string
}

func extraPreventivePetEntries() []extraPreventivePet {
	return []extraPreventivePet{
		{"1032456789", "ROCKY", "veterinario@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"1032456789", "NALA", "camila.rojas@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"1032456790", "MAX", "santiago.mejia@greta.com", "VACUNA POLIVALENTE", "FEBENDAZOL"},
		{"1032456790", "SIMBA", "mateo.herrera@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"1032456791", "LUCA", "valentina.castro@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"1032456791", "MILO", "mateo.herrera@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"1032456792", "THOR", "santiago.mejia@greta.com", "VACUNA POLIVALENTE", "IVERMECTINA"},
		{"1032456792", "ARENA", "camila.rojas@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"1032456793", "COCO", "isabela.ramirez@greta.com", "VACUNA POLIVALENTE", "FEBENDAZOL"},
		{"1032456794", "BRUNO", "veterinario@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"1032456794", "GATUBELA", "camila.rojas@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"1032456795", "KIARA", "santiago.mejia@greta.com", "VACUNA POLIVALENTE", "IVERMECTINA"},
		{"1032456795", "SALEM", "mateo.herrera@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"1032456796", "TOBY", "veterinario@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"1032456797", "PELUSA", "valentina.castro@greta.com", "VACUNA POLIVALENTE", "FEBENDAZOL"},
		{"1032456797", "MANCHAS", "camila.rojas@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"1032456798", "CHOCOLATE", "santiago.mejia@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"1032456798", "NUBE", "veterinario@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"36123456", "LOLA", "valentina.castro@greta.com", "VACUNA POLIVALENTE", "FIPRONIL"},
		{"16543210", "SIMON", "mateo.herrera@greta.com", "VACUNA TRIPLE FELINA", "PRAZICANTEL"},
		{"52987654", "DULCE", "mateo.herrera@greta.com", "VACUNA MIXOMATOSIS", "FEBENDAZOL"},
	}
}

func seedExtraPreventiveTreatments(ctx context.Context) error {
	vetEmails := []string{
		"veterinario@greta.com",
		"camila.rojas@greta.com",
		"santiago.mejia@greta.com",
		"valentina.castro@greta.com",
		"mateo.herrera@greta.com",
		"isabela.ramirez@greta.com",
	}
	vetsByEmail := map[string]uuid.UUID{}
	for _, email := range vetEmails {
		vet, err := seedVeterinarianByEmail(ctx, email)
		if err != nil {
			return err
		}
		vetsByEmail[email] = vet.ID
	}

	today := seedToday(ctx)
	entries := extraPreventivePetEntries()
	pets := make(map[string]models.Pet, len(entries))
	rows := make([]seedPreventiveTreatment, 0, len(entries)*2)

	for index, item := range entries {
		pet, err := seedPetByOwner(ctx, item.OwnerDocument, item.PetName)
		if err != nil {
			return fmt.Errorf("no se encontró la mascota %s para preventivos extra: %w", item.PetName, err)
		}
		pets[item.PetName] = pet

		upcomingDays := 45 + index*3
		if index%2 == 0 {
			upcomingDays = 2 + (index%7)*2
		}
		vaccineApplication := today.AddDays(-30 - index*3)
		vaccineNext := today.AddDays(upcomingDays)
		rows = append(rows, seedPreventiveTreatment{
			PetName:          item.PetName,
			VetEmail:         item.VetEmail,
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   item.Vaccine,
			Laboratory:       "LABORATORIOS BIOCARE",
			Lot:              fmt.Sprintf("VAC-%d-%02d", today.Year, index+1),
			ApplicationDate:  vaccineApplication,
			NextDoseDate:     vaccineNext,
			HasNextDose:      true,
			AdministeredDose: "1 ML",
			Notes:            "ESQUEMA DE VACUNACION AL DIA",
		})

		dewormApplication := today.AddDays(-20 - index*2)
		dewormNext := today.AddDays(60 + index*4)
		hasNext := index%3 != 0
		rows = append(rows, seedPreventiveTreatment{
			PetName:          item.PetName,
			VetEmail:         item.VetEmail,
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   item.Dewormer,
			Laboratory:       "ZOETIS",
			Lot:              fmt.Sprintf("DESP-%d-%02d", today.Year, index+1),
			ApplicationDate:  dewormApplication,
			NextDoseDate:     dewormNext,
			HasNextDose:      hasNext,
			AdministeredDose: "1 TABLETA",
			Notes:            "CONTROL PARASITARIO PERIODICO",
		})

		boosterApplication := today.AddDays(-210 - index*4)
		boosterNext := today.AddDays(90 + index*5)
		rows = append(rows, seedPreventiveTreatment{
			PetName:          item.PetName,
			VetEmail:         item.VetEmail,
			Type:             models.PreventiveTreatmentVacuna,
			BiologicalName:   item.Vaccine,
			Laboratory:       "LABORATORIOS BIOCARE",
			Lot:              fmt.Sprintf("REF-%d-%02d", today.Year, index+1),
			ApplicationDate:  boosterApplication,
			NextDoseDate:     boosterNext,
			HasNextDose:      true,
			AdministeredDose: "1 ML",
			Notes:            "REFUERZO ANUAL DE VACUNACION",
		})

		extraDewormApplication := today.AddDays(-130 - index*3)
		extraDewormNext := today.AddDays(120 + index*4)
		rows = append(rows, seedPreventiveTreatment{
			PetName:          item.PetName,
			VetEmail:         item.VetEmail,
			Type:             models.PreventiveTreatmentDesparasitacion,
			BiologicalName:   item.Dewormer,
			Laboratory:       "ZOETIS",
			Lot:              fmt.Sprintf("DESP2-%d-%02d", today.Year, index+1),
			ApplicationDate:  extraDewormApplication,
			NextDoseDate:     extraDewormNext,
			HasNextDose:      true,
			AdministeredDose: "1 TABLETA",
			Notes:            "REFUERZO DE DESPARASITACION",
		})
	}

	defaultVet := vetsByEmail["veterinario@greta.com"]
	return createSeedPreventiveTreatments(ctx, rows, pets, models.Veterinarian{ID: defaultVet}, vetsByEmail)
}
