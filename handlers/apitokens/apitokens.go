package apitokens

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/tokens"
)

// User busca el token que llega en Authorization Bearer
// Devuelve nil cuando el token no existe esta vencido o esta revocado
// El usuario tambien tiene que estar activo para poder entrar
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().
		WhereEq("token_hash", tokens.Hash(plain)).
		With("user").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	now := date.Now(r)
	if token.RevokedAt != nil || !now.Before(token.ExpiresAt) {
		return nil, nil
	}
	if token.User == nil || !token.User.IsActive {
		return nil, nil
	}

	if err := model.Update(r, &token, db.Values{"last_used_at": now}); err != nil {
		return nil, err
	}

	return token.User, nil
}
