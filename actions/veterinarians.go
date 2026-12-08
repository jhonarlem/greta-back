package actions

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/model"

	"app/models"
)

// VeterinarianForUser busca el perfil profesional de la cuenta autenticada
// Se usa en /veterinarians/me y en la policy de actualizacion
func VeterinarianForUser(ctx context.Context, user *models.User) (*models.Veterinarian, error) {
	veterinarian, err := model.Query[models.Veterinarian]().
		WhereEq("user_id", user.ID).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &veterinarian, nil
}
