package actions

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/model"

	"app/models"
)

// OwnerForUser busca el tercero activo con rol de propietario vinculado a la cuenta
// Se usa en el handler y en la policy para no confiar en el owner_id que manda el cliente
func OwnerForUser(ctx context.Context, user *models.User) (*models.ThirdParty, error) {
	owner, err := model.Query[models.ThirdParty]().
		WhereEq("user_id", user.ID).
		WhereEq("is_owner", true).
		WhereEq("is_active", true).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &owner, nil
}
