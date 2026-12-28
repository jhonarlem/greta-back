package seeders

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
)

type seedVetProfile struct {
	Card      string
	Specialty string
}

var seedVetProfiles = map[string]seedVetProfile{
	"veterinario@greta.com":      {Card: "COMVEZCOL-12345", Specialty: "MEDICINA GENERAL"},
	"camila.rojas@greta.com":     {Card: "COMVEZCOL-20418", Specialty: "MEDICINA INTERNA"},
	"santiago.mejia@greta.com":   {Card: "COMVEZCOL-19872", Specialty: "CIRUGIA VETERINARIA"},
	"valentina.castro@greta.com": {Card: "COMVEZCOL-22315", Specialty: "DERMATOLOGIA VETERINARIA"},
	"mateo.herrera@greta.com":    {Card: "COMVEZCOL-21764", Specialty: "FELINOS Y EXOTICOS"},
	"isabela.ramirez@greta.com":  {Card: "COMVEZCOL-23109", Specialty: "ODONTOLOGIA VETERINARIA"},
}

// Veterinarians crea un perfil profesional para cada cuenta con rol veterinario.
// Si la tarjeta de demostracion ya esta tomada usa una tarjeta unica del usuario.
func veterinarians(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return err
	}

	vets, err := model.Query[models.User]().
		WhereEq("role", models.RoleVeterinario).
		Get(ctx)
	if err != nil {
		return err
	}

	profiles := map[string]seedVetProfile{}
	for email, profile := range seedVetProfiles {
		profiles[email] = profile
	}
	for email, profile := range extraBatchVetProfiles() {
		profiles[email] = profile
	}

	for _, user := range vets {
		exists, err := model.Query[models.Veterinarian]().
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		profile, ok := profiles[user.Email]
		if !ok {
			profile = seedVetProfile{
				Card:      "COMVEZCOL-SEED-" + strings.ToUpper(user.ID.String()),
				Specialty: "MEDICINA GENERAL",
			}
		}

		taken, err := model.Query[models.Veterinarian]().
			WhereEq("professional_card", profile.Card).
			Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			profile.Card = "COMVEZCOL-SEED-" + strings.ToUpper(user.ID.String())
		}

		if err := model.Create(ctx, &models.Veterinarian{
			UserID:           user.ID,
			ProfessionalCard: profile.Card,
			Specialty:        seedPtr(profile.Specialty),
			IsActive:         true,
		}); err != nil {
			return err
		}
	}

	return nil
}
