package middleware

import (
	"net/http"
	"slices"

	"go.laravel.com/web"

	"app/models"
)

// RequireRole deja pasar solo los usuarios cuyo rol esta en la lista
// Se usa despues del guard Bearer porque necesita el usuario en el contexto
type RequireRole struct {
	Roles []models.Role
}

func (m RequireRole) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	if !slices.Contains(m.Roles, user.Role) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
