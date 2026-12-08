package seeders

import (
	"context"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Appointments deja tres citas de ejemplo para LUNA y MICHI con el veterinario de prueba
// Se puede correr varias veces porque busca por mascota y hora de inicio
func appointments(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "pets"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "veterinarians"); err != nil {
		return err
	}

	luna, err := model.Query[models.Pet]().WhereEq("name", "LUNA").First(ctx)
	if err != nil {
		return err
	}
	michi, err := model.Query[models.Pet]().WhereEq("name", "MICHI").First(ctx)
	if err != nil {
		return err
	}

	user, err := model.Query[models.User]().WhereEq("email", "veterinario@greta.com").First(ctx)
	if err != nil {
		return err
	}
	veterinarian, err := model.Query[models.Veterinarian]().WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return err
	}

	seed := []struct {
		PetID   uuid.UUID
		StartAt time.Time
		EndAt   time.Time
		Reason  string
		Status  models.AppointmentStatus
	}{
		{
			PetID:   luna.ID,
			StartAt: time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC),
			EndAt:   time.Date(2026, 12, 20, 15, 30, 0, 0, time.UTC),
			Reason:  "CONSULTA GENERAL",
			Status:  models.AppointmentProgramada,
		},
		{
			PetID:   michi.ID,
			StartAt: time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC),
			EndAt:   time.Date(2026, 12, 21, 16, 30, 0, 0, time.UTC),
			Reason:  "VACUNACION",
			Status:  models.AppointmentProgramada,
		},
		{
			PetID:   luna.ID,
			StartAt: time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC),
			EndAt:   time.Date(2026, 12, 5, 14, 30, 0, 0, time.UTC),
			Reason:  "CONTROL",
			Status:  models.AppointmentCompletada,
		},
	}

	for _, item := range seed {
		_, _, err := model.FirstOrCreate[models.Appointment](ctx, db.Values{
			"pet_id":   item.PetID,
			"start_at": item.StartAt,
		}, db.Values{
			"veterinarian_id": veterinarian.ID,
			"end_at":          item.EndAt,
			"reason":          item.Reason,
			"status":          item.Status,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
