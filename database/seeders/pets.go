package seeders

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type seedPet struct {
	OwnerDocument   string
	Name            string
	Species         models.Species
	Breed           string
	Sex             models.Sex
	BirthDate       date.Date
	Color           string
	Neutered        bool
	CurrentWeightKg string
}

func seedPetEntries() []seedPet {
	base := []seedPet{
		{OwnerDocument: "1020304050", Name: "LUNA", Species: models.SpeciesPerro, Breed: "LABRADOR", Sex: models.SexHembra, BirthDate: date.Date{Year: 2021, Month: 3, Day: 14}, Color: "DORADO", Neutered: true, CurrentWeightKg: "12.50"},
		{OwnerDocument: "1020304050", Name: "MICHI", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2022, Month: 8, Day: 2}, Color: "NEGRO", Neutered: true, CurrentWeightKg: "4.20"},

		{OwnerDocument: "1032456789", Name: "ROCKY", Species: models.SpeciesPerro, Breed: "MESTIZO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2020, Month: 5, Day: 10}, Color: "NEGRO", Neutered: false, CurrentWeightKg: "18.40"},
		{OwnerDocument: "1032456789", Name: "NALA", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexHembra, BirthDate: date.Date{Year: 2021, Month: 9, Day: 18}, Color: "GRIS", Neutered: true, CurrentWeightKg: "3.80"},
		{OwnerDocument: "1032456790", Name: "MAX", Species: models.SpeciesPerro, Breed: "LABRADOR", Sex: models.SexMacho, BirthDate: date.Date{Year: 2019, Month: 2, Day: 14}, Color: "DORADO", Neutered: true, CurrentWeightKg: "31.20"},
		{OwnerDocument: "1032456790", Name: "SIMBA", Species: models.SpeciesGato, Breed: "MESTIZO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2022, Month: 4, Day: 3}, Color: "NARANJA", Neutered: false, CurrentWeightKg: "4.50"},
		{OwnerDocument: "1032456791", Name: "LUCA", Species: models.SpeciesPerro, Breed: "POODLE", Sex: models.SexHembra, BirthDate: date.Date{Year: 2020, Month: 11, Day: 25}, Color: "BLANCO", Neutered: true, CurrentWeightKg: "6.30"},
		{OwnerDocument: "1032456791", Name: "MILO", Species: models.SpeciesGato, Breed: "SIAMES", Sex: models.SexMacho, BirthDate: date.Date{Year: 2023, Month: 1, Day: 15}, Color: "CREMA", Neutered: true, CurrentWeightKg: "4.10"},
		{OwnerDocument: "1032456792", Name: "THOR", Species: models.SpeciesPerro, Breed: "PASTOR ALEMAN", Sex: models.SexMacho, BirthDate: date.Date{Year: 2018, Month: 7, Day: 20}, Color: "NEGRO Y CAFE", Neutered: true, CurrentWeightKg: "38.60"},
		{OwnerDocument: "1032456792", Name: "ARENA", Species: models.SpeciesPerro, Breed: "HUSKY SIBERIANO", Sex: models.SexHembra, BirthDate: date.Date{Year: 2021, Month: 3, Day: 8}, Color: "BLANCO Y GRIS", Neutered: true, CurrentWeightKg: "22.40"},
		{OwnerDocument: "1032456793", Name: "COCO", Species: models.SpeciesPerro, Breed: "GOLDEN RETRIEVER", Sex: models.SexHembra, BirthDate: date.Date{Year: 2019, Month: 9, Day: 12}, Color: "DORADO", Neutered: true, CurrentWeightKg: "29.80"},
		{OwnerDocument: "1032456793", Name: "PISTACHO", Species: models.SpeciesAve, Breed: "PERICO AUSTRALIANO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2022, Month: 6, Day: 1}, Color: "VERDE", Neutered: false, CurrentWeightKg: "0.08"},
		{OwnerDocument: "1032456794", Name: "BRUNO", Species: models.SpeciesPerro, Breed: "BULLDOG FRANCES", Sex: models.SexMacho, BirthDate: date.Date{Year: 2021, Month: 12, Day: 5}, Color: "ATIGRADO", Neutered: true, CurrentWeightKg: "12.60"},
		{OwnerDocument: "1032456794", Name: "GATUBELA", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexHembra, BirthDate: date.Date{Year: 2023, Month: 5, Day: 19}, Color: "NEGRO", Neutered: false, CurrentWeightKg: "3.90"},
		{OwnerDocument: "1032456795", Name: "KIARA", Species: models.SpeciesPerro, Breed: "BORDER COLLIE", Sex: models.SexHembra, BirthDate: date.Date{Year: 2020, Month: 8, Day: 30}, Color: "BLANCO Y NEGRO", Neutered: true, CurrentWeightKg: "16.70"},
		{OwnerDocument: "1032456795", Name: "SALEM", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2022, Month: 10, Day: 31}, Color: "NEGRO", Neutered: true, CurrentWeightKg: "4.60"},
		{OwnerDocument: "1032456796", Name: "TOBY", Species: models.SpeciesPerro, Breed: "BEAGLE", Sex: models.SexMacho, BirthDate: date.Date{Year: 2021, Month: 7, Day: 14}, Color: "TRICOLOR", Neutered: true, CurrentWeightKg: "11.20"},
		{OwnerDocument: "1032456796", Name: "CANELA", Species: models.SpeciesConejo, Breed: "MINI LOP", Sex: models.SexHembra, BirthDate: date.Date{Year: 2023, Month: 2, Day: 11}, Color: "CAFE", Neutered: false, CurrentWeightKg: "1.65"},
		{OwnerDocument: "1032456797", Name: "PELUSA", Species: models.SpeciesPerro, Breed: "SHIH TZU", Sex: models.SexHembra, BirthDate: date.Date{Year: 2022, Month: 1, Day: 22}, Color: "BLANCO", Neutered: true, CurrentWeightKg: "5.40"},
		{OwnerDocument: "1032456797", Name: "MANCHAS", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2021, Month: 6, Day: 9}, Color: "BLANCO Y NEGRO", Neutered: true, CurrentWeightKg: "4.80"},
		{OwnerDocument: "1032456798", Name: "CHOCOLATE", Species: models.SpeciesPerro, Breed: "CRIOLLO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2020, Month: 4, Day: 17}, Color: "CAFE", Neutered: false, CurrentWeightKg: "20.50"},
		{OwnerDocument: "1032456798", Name: "NUBE", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexHembra, BirthDate: date.Date{Year: 2023, Month: 8, Day: 8}, Color: "BLANCO", Neutered: false, CurrentWeightKg: "3.60"},
		{OwnerDocument: "36123456", Name: "LOLA", Species: models.SpeciesPerro, Breed: "MALTES", Sex: models.SexHembra, BirthDate: date.Date{Year: 2019, Month: 12, Day: 1}, Color: "BLANCO", Neutered: true, CurrentWeightKg: "4.90"},
		{OwnerDocument: "36123456", Name: "PEPE", Species: models.SpeciesHamster, Breed: "SIRIO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2024, Month: 1, Day: 20}, Color: "DORADO", Neutered: false, CurrentWeightKg: "0.15"},
		{OwnerDocument: "16543210", Name: "SIMON", Species: models.SpeciesGato, Breed: "CRIOLLO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2022, Month: 2, Day: 27}, Color: "GRIS", Neutered: false, CurrentWeightKg: "4.30"},
		{OwnerDocument: "52987654", Name: "DULCE", Species: models.SpeciesConejo, Breed: "ENANO HOLANDES", Sex: models.SexHembra, BirthDate: date.Date{Year: 2023, Month: 9, Day: 14}, Color: "BLANCO Y CAFE", Neutered: false, CurrentWeightKg: "1.40"},
		{OwnerDocument: "80321456", Name: "TORNADO", Species: models.SpeciesCaballo, Breed: "CRIOLLO COLOMBIANO", Sex: models.SexMacho, BirthDate: date.Date{Year: 2017, Month: 5, Day: 3}, Color: "ZAINO", Neutered: true, CurrentWeightKg: "380.00"},
		{OwnerDocument: "1012345678", Name: "TOMAS", Species: models.SpeciesTortuga, Breed: "MORROCOY", Sex: models.SexMacho, BirthDate: date.Date{Year: 2015, Month: 3, Day: 10}, Color: "VERDE Y AMARILLO", Neutered: false, CurrentWeightKg: "2.30"},
		{OwnerDocument: "1012345678", Name: "CHOMPI", Species: models.SpeciesCobaya, Breed: "PERUANA", Sex: models.SexHembra, BirthDate: date.Date{Year: 2023, Month: 11, Day: 5}, Color: "TRICOLOR", Neutered: true, CurrentWeightKg: "0.90"},
	}
	return append(base, extraBatchPets()...)
}

// Pets conserva LUNA y MICHI y agrega mascotas de varios propietarios y especies.
// Se puede correr varias veces porque busca por dueño y nombre.
func pets(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "third_parties"); err != nil {
		return err
	}

	for index, item := range seedPetEntries() {
		owner, err := seedThirdPartyByDocument(ctx, item.OwnerDocument)
		if err != nil {
			return fmt.Errorf("no se encontró el propietario %s para la mascota %s: %w", item.OwnerDocument, item.Name, err)
		}

		breed := item.Breed
		color := item.Color
		weight := numeric.MustParse(item.CurrentWeightKg)
		var microchip *string
		if item.OwnerDocument != "1020304050" {
			microchip = seedPtr(fmt.Sprintf("98514100%07d", index+1))
		}

		_, _, err = model.FirstOrCreate[models.Pet](ctx, db.Values{
			"owner_id": owner.ID,
			"name":     item.Name,
		}, db.Values{
			"species":           item.Species,
			"breed":             &breed,
			"sex":               item.Sex,
			"birth_date_approx": item.BirthDate,
			"color":             &color,
			"neutered":          item.Neutered,
			"microchip_number":  microchip,
			"current_weight_kg": weight,
			"status":            models.PetStatusActiva,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
