package routes

import (
	"go.laravel.com/routing"

	"app/handlers/pets"
)

func petRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/pets", pets.Index)
	authed.Post("/pets", pets.Store)
	authed.Get("/pets/{pet}", pets.Show)
	authed.Patch("/pets/{pet}", pets.Update)
	authed.Delete("/pets/{pet}", pets.Destroy)
}
