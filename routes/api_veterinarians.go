package routes

import (
	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/apitokens"
	"app/handlers/veterinarians"
)

func veterinarianRoutes(route *routing.Router) {
	authed := route.Middleware(frameworkauth.Via(apitokens.User))

	authed.Get("/veterinarians", veterinarians.Index)
	authed.Post("/veterinarians", veterinarians.Store)
	authed.Get("/veterinarians/me", veterinarians.Me)
	authed.Get("/veterinarians/{veterinarian}", veterinarians.Show)
	authed.Patch("/veterinarians/{veterinarian}", veterinarians.Update)
	authed.Delete("/veterinarians/{veterinarian}", veterinarians.Destroy)
}
