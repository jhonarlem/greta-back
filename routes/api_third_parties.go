package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/thirdparties"
	appmiddleware "app/middleware"
	"app/models"
)

func thirdPartyRoutes(route *routing.Router) {
	admin := route.Middleware(
		frameworkauth.Via(apitokens.User),
		appmiddleware.RequireRole{Roles: []models.Role{models.RoleAdmin}},
	)

	admin.Get("/third-parties", thirdparties.Index)
	admin.Post("/third-parties", thirdparties.Store)
	admin.Get("/third-parties/{thirdParty}", thirdparties.Show)
	admin.Patch("/third-parties/{thirdParty}", thirdparties.Update)
	admin.Delete("/third-parties/{thirdParty}", thirdparties.Destroy)
}
