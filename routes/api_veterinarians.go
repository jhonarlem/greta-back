package routes

import (
	"go.laravel.com/routing"

	"app/handlers/veterinarians"
)

func veterinarianRoutes(route *routing.Router) {
	authed := authedRoutes(route)

	authed.Get("/veterinarians", veterinarians.Index)
	authed.Post("/veterinarians", veterinarians.Store)
	authed.Get("/veterinarians/me", veterinarians.Me)
	authed.Get("/veterinarians/{veterinarian}", veterinarians.Show)
	authed.Patch("/veterinarians/{veterinarian}", veterinarians.Update)
	authed.Delete("/veterinarians/{veterinarian}", veterinarians.Destroy)
}
