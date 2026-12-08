package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// Pets deja dos mascotas de ejemplo de Juan Perez
// Se puede correr varias veces porque busca por dueño y nombre
func pets(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "third_parties"); err != nil {
		return err
	}

	owner, err := model.Query[models.ThirdParty]().
		WhereEq("document_number", "1020304050").
		First(ctx)
	if err != nil {
		return err
	}

	lunaBirth := date.Date{Year: 2021, Month: 3, Day: 14}
	lunaWeight := numeric.MustParse("12.50")
	lunaBreed := "LABRADOR"
	lunaColor := "DORADO"

	michiBirth := date.Date{Year: 2022, Month: 8, Day: 2}
	michiWeight := numeric.MustParse("4.20")
	michiBreed := "CRIOLLO"
	michiColor := "NEGRO"

	seed := []struct {
		Name            string
		Species         models.Species
		Breed           *string
		Sex             models.Sex
		BirthDateApprox *date.Date
		Color           *string
		Neutered        bool
		CurrentWeightKg *numeric.Decimal
	}{
		{
			Name:            "LUNA",
			Species:         models.SpeciesPerro,
			Breed:           &lunaBreed,
			Sex:             models.SexHembra,
			BirthDateApprox: &lunaBirth,
			Color:           &lunaColor,
			Neutered:        true,
			CurrentWeightKg: &lunaWeight,
		},
		{
			Name:            "MICHI",
			Species:         models.SpeciesGato,
			Breed:           &michiBreed,
			Sex:             models.SexMacho,
			BirthDateApprox: &michiBirth,
			Color:           &michiColor,
			Neutered:        true,
			CurrentWeightKg: &michiWeight,
		},
	}

	for _, item := range seed {
		_, _, err := model.FirstOrCreate[models.Pet](ctx, db.Values{
			"owner_id": owner.ID,
			"name":     item.Name,
		}, db.Values{
			"species":           item.Species,
			"breed":             item.Breed,
			"sex":               item.Sex,
			"birth_date_approx": item.BirthDateApprox,
			"color":             item.Color,
			"neutered":          item.Neutered,
			"current_weight_kg": item.CurrentWeightKg,
			"status":            models.PetStatusActiva,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
