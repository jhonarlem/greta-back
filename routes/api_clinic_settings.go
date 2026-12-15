package routes

import (
	"go.laravel.com/routing"

	"app/handlers/clinicsettings"
	appmiddleware "app/middleware"
	"app/models"
)

func clinicSettingsRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/settings", clinicsettings.Show)

	admin := authed.Middleware(
		appmiddleware.RequireRole{Roles: []models.Role{models.RoleAdmin}},
	)
	admin.Patch("/settings", clinicsettings.Update)
}
