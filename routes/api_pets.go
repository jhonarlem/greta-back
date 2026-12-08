package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/pets"
)

func petRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/pets", pets.Index)
	authed.Post("/pets", pets.Store)
	authed.Get("/pets/{pet}", pets.Show)
	authed.Patch("/pets/{pet}", pets.Update)
	authed.Delete("/pets/{pet}", pets.Destroy)
}
