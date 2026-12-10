package seeders

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Veterinarians deja el perfil del usuario veterinario de prueba
// Se puede correr varias veces porque busca por user_id
func veterinarians(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return err
	}

	user, err := model.Query[models.User]().
		WhereEq("email", "veterinario@greta.com").
		First(ctx)
	if err != nil {
		return err
	}

	specialty := "MEDICINA GENERAL"
	card := "COMVEZCOL-12345"

	// Si la tarjeta de ejemplo ya esta tomada por otro perfil usamos una propia del usuario
	taken, err := model.Query[models.Veterinarian]().
		WhereEq("professional_card", card).
		Exists(ctx)
	if err != nil {
		return err
	}
	if taken {
		card = "COMVEZCOL-SEED-" + strings.ToUpper(user.ID.String())
	}

	_, _, err = model.FirstOrCreate[models.Veterinarian](ctx, db.Values{
		"user_id": user.ID,
	}, db.Values{
		"professional_card": card,
		"specialty":         specialty,
		"is_active":         true,
	})
	if err != nil {
		return err
	}

	return nil
}
