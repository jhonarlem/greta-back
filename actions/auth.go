package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/tokens"
)

// IssueToken crea un token nuevo y devuelve el valor plano una sola vez
// En la base queda el hash y la fecha de expiracion sale de la configuracion
func IssueToken(ctx context.Context, user *models.User, name string) (string, *models.APIToken, error) {
	plain, err := tokens.Generate()
	if err != nil {
		return "", nil, err
	}

	if name == "" {
		name = "default"
	}

	ttl := services.From(ctx).TokenTTL
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}

	token := models.APIToken{
		UserID:    user.ID,
		Name:      name,
		TokenHash: tokens.Hash(plain),
		ExpiresAt: date.Now(ctx).Add(ttl),
	}
	if err := model.Create(ctx, &token); err != nil {
		return "", nil, err
	}

	return plain, &token, nil
}

// RevokeToken marca el token como revocado sin borrar la fila
// Asi queda el rastro de cuando se cerro la sesion
func RevokeToken(ctx context.Context, token *models.APIToken) error {
	return model.Update(ctx, token, db.Values{"revoked_at": date.Now(ctx)})
}

// RevokeCurrentToken busca el token que llego en el header y lo revoca
// Si el token ya no existe no pasa nada porque el logout queda idempotente
func RevokeCurrentToken(ctx context.Context, plain string) error {
	token, err := model.Query[models.APIToken]().
		WhereEq("token_hash", tokens.Hash(plain)).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}

		return err
	}

	return RevokeToken(ctx, &token)
}
